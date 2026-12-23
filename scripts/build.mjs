import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { deterministicGzip, extractFileFromTarGz, readZip, writeZip } from './zip-utils.mjs';
import { generatePanelScript } from './generate-panel-script.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');
const VENDOR_DIR = path.join(ROOT, 'vendor');
const DIST_DIR = path.join(ROOT, 'dist');
const MODULE_DIR = path.join(ROOT, 'module');
const PANEL_DIR = path.join(ROOT, 'panel');
const FRONTEND_DIST_DIR = path.join(ROOT, 'frontend', 'dist');

function sha256(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex');
}

function readJson(p) {
  return JSON.parse(fs.readFileSync(p, 'utf8'));
}

function walkFiles(dir, prefix = '') {
  const out = [];
  for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
    const abs = path.join(dir, ent.name);
    const rel = prefix ? `${prefix}/${ent.name}` : ent.name;
    if (ent.isDirectory()) {
      out.push(...walkFiles(abs, rel));
    } else {
      out.push({ abs, rel });
    }
  }
  return out;
}

function ensureVerifiedDownload({ filename, url, sha256: expectedSha }) {
  fs.mkdirSync(VENDOR_DIR, { recursive: true });
  const filePath = path.join(VENDOR_DIR, filename);
  if (!fs.existsSync(filePath)) {
    console.log(`Downloading ${url} ...`);
    const args = ['-fSL', url, '-o', filePath];
    const proxy = process.env.HTTPS_PROXY || process.env.HTTP_PROXY;
    if (proxy) args.unshift('-x', proxy);
    execFileSync('curl', args, { stdio: 'inherit' });
  }
  const buf = fs.readFileSync(filePath);
  const actual = sha256(buf);
  if (actual !== expectedSha) {
    throw new Error(
      `SHA-256 mismatch for ${filename}!\n  Expected: ${expectedSha}\n  Actual:   ${actual}`
    );
  }
  return buf;
}

function ensureBaseZip(meta) {
  return ensureVerifiedDownload(meta.basePackage);
}

function isExecutableEntry(rel) {
  return (
    rel.endsWith('.sh') ||
    rel === 'META-INF/com/google/android/update-binary' ||
    rel === 'keycheck' ||
    rel === 'sfm/singBox' ||
    rel === 'sfm/sfm-daemon'
  );
}

function renderModuleProp(meta) {
  const lines = [
    `id=${meta.moduleId}`,
    `name=${meta.moduleName}`,
    `version=${meta.version}`,
    `versionCode=${meta.versionCode}`,
    `author=${meta.author}`,
    `description=${meta.description}`,
  ];
  if (meta.updateJson) {
    lines.push(`updateJson=${meta.updateJson}`);
  }
  return lines.join('\n') + '\n';
}

async function main() {
  const panelOnly = process.argv.includes('--panel-only');
  const meta = readJson(path.join(ROOT, 'version.json'));
  fs.mkdirSync(DIST_DIR, { recursive: true });

  const indexHtml = fs.readFileSync(path.join(PANEL_DIR, 'index.html'));
  const initJs = fs.readFileSync(path.join(PANEL_DIR, 'Initialization.js'));
  const indexGz = deterministicGzip(indexHtml);
  const initJsGz = deterministicGzip(initJs);

  // 1. Always build single-step panel upgrade script.
  const panelScript = generatePanelScript({
    version: meta.version,
    indexGz,
    initJsGz,
    knownPanelHashes: meta.knownPanelHashes,
    knownInitJsHashes: meta.knownInitJsHashes,
  });
  const panelScriptName = `SFM-${meta.version}.sh`;
  const panelScriptPath = path.join(DIST_DIR, panelScriptName);
  fs.writeFileSync(panelScriptPath, panelScript, 'utf8');

  const artifacts = [
    { name: panelScriptName, sha: sha256(Buffer.from(panelScript, 'utf8')), size: Buffer.byteLength(panelScript, 'utf8') },
  ];

  if (!panelOnly) {
    // 2. Build full Magisk/KSU/APatch module ZIP from verified upstream base + repo overlays.
    const baseZipBuf = ensureBaseZip(meta);
    const entries = readZip(baseZipBuf);

    // Remove unused legacy SRS files listed in version.json
    for (const deadPath of meta.removeLegacyUnusedSrs || []) {
      entries.delete(deadPath);
    }

    // Upgrade singBox core binary if singBoxCore is configured in version.json
    if (meta.singBoxCore) {
      const coreArchive = ensureVerifiedDownload(meta.singBoxCore);
      const coreBin = extractFileFromTarGz(coreArchive, meta.singBoxCore.binaryPath);
      entries.set('sfm/singBox', {
        name: 'sfm/singBox',
        data: coreBin,
        isDir: false,
        mode: 0o100755,
      });
      console.log(
        `Upgraded sfm/singBox -> official SagerNet/sing-box v${meta.singBoxCore.version} (${(coreBin.length / 1024 / 1024).toFixed(2)} MiB)`
      );
    }

    // P2-2: Pure-Go static daemon replaces legacy Termux Node.js bundle, handle, and converter
    if (meta.useGoDaemon) {
      const daemonCandidate = process.env.SFM_DAEMON_PATH || path.join(DIST_DIR, 'sfm-daemon');
      entries.delete('sfm/bundle');
      entries.delete('handle');
      entries.delete('sfm/converter');
      if (fs.existsSync(daemonCandidate)) {
        const daemonBuf = fs.readFileSync(daemonCandidate);
        entries.set('sfm/sfm-daemon', {
          name: 'sfm/sfm-daemon',
          data: daemonBuf,
          isDir: false,
          mode: 0o100755,
        });
        console.log(`Embedded pure-Go sfm-daemon: ${(daemonBuf.length / 1024 / 1024).toFixed(2)} MiB`);
      } else if (process.env.CI) {
        throw new Error(`Missing compiled pure-Go daemon binary at ${daemonCandidate}`);
      } else {
        console.warn(`Warning: ${daemonCandidate} not found locally; ZIP will omit sfm/sfm-daemon until compiled with Go.`);
      }
    } else if (meta.patchBackend) {
      const { patchBundle, patchHandle } = await import('../backend/patch-bundle.mjs');
      const bundleEntry = entries.get('sfm/bundle');
      const handleEntry = entries.get('handle');
      if (!bundleEntry || !handleEntry) {
        throw new Error('Base ZIP missing sfm/bundle or handle');
      }
      const patchedBundle = patchBundle(bundleEntry.data.toString('utf8'), { version: meta.version });
      const patchedHandle = patchHandle(handleEntry.data.toString('utf8'));
      entries.set('sfm/bundle', {
        name: 'sfm/bundle',
        data: Buffer.from(patchedBundle, 'utf8'),
        isDir: false,
        mode: 0o100644,
      });
      entries.set('handle', {
        name: 'handle',
        data: Buffer.from(patchedHandle, 'utf8'),
        isDir: false,
        mode: 0o100644,
      });
      console.log(
        `Patched backend: sfm/bundle ${(bundleEntry.data.length / 1024).toFixed(0)} KiB -> ${(Buffer.byteLength(patchedBundle, 'utf8') / 1024).toFixed(0)} KiB`
      );
    }

    // Overlay all source files from module/
    for (const { abs, rel } of walkFiles(MODULE_DIR)) {
      const data = fs.readFileSync(abs);
      entries.set(rel, {
        name: rel,
        data,
        isDir: false,
        mode: isExecutableEntry(rel) ? 0o100755 : 0o100644,
      });
    }

    // Overlay generated module.prop & panel assets
    entries.set('module.prop', {
      name: 'module.prop',
      data: Buffer.from(renderModuleProp(meta), 'utf8'),
      isDir: false,
      mode: 0o100644,
    });

    if (fs.existsSync(path.join(FRONTEND_DIST_DIR, 'index.html'))) {
      // Replace legacy 2024 prebuilt frontend completely with freshly compiled standalone frontend/dist/
      for (const k of [...entries.keys()]) {
        if (k.startsWith('sfm/src/maho/')) entries.delete(k);
      }
      entries.set('sfm/src/maho/', { name: 'sfm/src/maho/', data: Buffer.alloc(0), isDir: true, mode: 0o040755 });
      const feFiles = walkFiles(FRONTEND_DIST_DIR);
      let feTotalGz = 0;
      const seenDirs = new Set(['sfm/src/maho/']);
      for (const { abs, rel } of feFiles) {
        const normRel = rel.replace(/\\/g, '/');
        const dirParts = normRel.split('/').slice(0, -1);
        let cur = 'sfm/src/maho/';
        for (const dp of dirParts) {
          cur += dp + '/';
          if (!seenDirs.has(cur)) {
            seenDirs.add(cur);
            entries.set(cur, { name: cur, data: Buffer.alloc(0), isDir: true, mode: 0o040755 });
          }
        }
        const rawBuf = fs.readFileSync(abs);
        const gzBuf = deterministicGzip(rawBuf);
        feTotalGz += gzBuf.length;
        entries.set(`sfm/src/maho/${normRel}.gz`, {
          name: `sfm/src/maho/${normRel}.gz`,
          data: gzBuf,
          isDir: false,
          mode: 0o100644,
        });
      }
      console.log(
        `Embedded standalone Vue 3 frontend: ${feFiles.length} files (${(feTotalGz / 1024).toFixed(1)} KiB gz, zero sourcemap bloat)`
      );
    } else if (process.env.CI) {
      throw new Error(`Missing built standalone frontend at ${FRONTEND_DIST_DIR}; run npm --prefix frontend run build first.`);
    } else {
      console.warn(`Warning: ${FRONTEND_DIST_DIR} not found; falling back to legacy base ZIP frontend + panel/ overlay.`);
      entries.set('sfm/src/maho/index.html.gz', {
        name: 'sfm/src/maho/index.html.gz',
        data: indexGz,
        isDir: false,
        mode: 0o100644,
      });
      entries.set('sfm/src/maho/Initialization.js.gz', {
        name: 'sfm/src/maho/Initialization.js.gz',
        data: initJsGz,
        isDir: false,
        mode: 0o100644,
      });
    }

    // Embed freshly built open-source companion APK if present (dist/base.apk or SFM_APK_PATH)
    const apkCandidate = process.env.SFM_APK_PATH || path.join(DIST_DIR, 'base.apk');
    if (fs.existsSync(apkCandidate)) {
      const apkBuf = fs.readFileSync(apkCandidate);
      entries.set('base.apk', {
        name: 'base.apk',
        data: apkBuf,
        isDir: false,
        mode: 0o100644,
      });
      const standaloneApkName = `SFM-${meta.version}.apk`;
      const standaloneApkPath = path.join(DIST_DIR, standaloneApkName);
      fs.writeFileSync(standaloneApkPath, apkBuf);
      artifacts.push({ name: standaloneApkName, sha: sha256(apkBuf), size: apkBuf.length });
      console.log(`Embedded open-source companion APK: ${(apkBuf.length / 1024).toFixed(1)} KiB`);
    }

    // Ensure required empty directories exist in the archive
    for (const dirName of ['sfm/src/log/', 'sfm/ProxyProviders/', 'sfm/Dashboard/']) {
      if (!entries.has(dirName)) {
        entries.set(dirName, { name: dirName, data: Buffer.alloc(0), isDir: true, mode: 0o040755 });
      }
    }

    // Normalize file permissions across all entries (no 7777!)
    for (const [name, entry] of entries) {
      if (entry.isDir) {
        entry.mode = 0o040755;
      } else {
        entry.mode = isExecutableEntry(name) ? 0o100755 : 0o100644;
      }
    }

    const outZipName = `SFM-${meta.version}.zip`;
    const outZipPath = path.join(DIST_DIR, outZipName);
    const outZipBuf = writeZip(entries.values());
    fs.writeFileSync(outZipPath, outZipBuf);

    artifacts.unshift({ name: outZipName, sha: sha256(outZipBuf), size: outZipBuf.length });
  }

  // Write SHA256SUMS.txt + panel hash manifest for CI & release notes
  const sums = artifacts.map((a) => `${a.sha}  ${a.name}`).join('\n') + '\n';
  fs.writeFileSync(path.join(DIST_DIR, 'SHA256SUMS.txt'), sums, 'utf8');

  const manifest = {
    version: meta.version,
    versionCode: meta.versionCode,
    indexHtmlGzSha256: sha256(indexGz),
    initJsGzSha256: sha256(initJsGz),
    artifacts,
  };
  fs.writeFileSync(path.join(DIST_DIR, 'build-manifest.json'), JSON.stringify(manifest, null, 2) + '\n', 'utf8');

  console.log('\n=== Build Summary ===');
  for (const a of artifacts) {
    console.log(`  ${a.sha}  ${a.name} (${(a.size / 1024).toFixed(1)} KiB)`);
  }
  console.log(`  index.html.gz sha256:        ${manifest.indexHtmlGzSha256}`);
  console.log(`  Initialization.js.gz sha256: ${manifest.initJsGzSha256}`);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
