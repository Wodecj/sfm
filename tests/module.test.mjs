import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import zlib from 'node:zlib';
import { fileURLToPath } from 'node:url';
import { readZip } from '../scripts/zip-utils.mjs';
import { extractChangelogSection } from '../scripts/extract-changelog.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');

test('version.json has valid release metadata', () => {
  const meta = JSON.parse(fs.readFileSync(path.join(ROOT, 'version.json'), 'utf8'));
  assert.match(meta.version, /^\d{8}(\.\d+)?$/);
  assert.ok(Number.isInteger(meta.versionCode) && meta.versionCode >= 9);
  assert.equal(meta.moduleId, 'SingBox_For_Magisk');
  assert.equal(meta.basePackage.sha256.length, 64);
  assert.ok(Array.isArray(meta.knownPanelHashes) && meta.knownPanelHashes.length >= 3);

  // update.json and CHANGELOG.md must stay in sync with version.json
  const upd = JSON.parse(fs.readFileSync(path.join(ROOT, 'update.json'), 'utf8'));
  assert.equal(upd.version, `v${meta.version}`);
  assert.equal(upd.versionCode, meta.versionCode);
  assert.equal(upd.zipUrl, `https://github.com/Wodecj/sfm/releases/download/v${meta.version}/SFM-${meta.version}.zip`);
  assert.match(upd.changelog, /^https:\/\/raw\.githubusercontent\.com\/Wodecj\/sfm\/main\/CHANGELOG\.md$/);

  const changelog = fs.readFileSync(path.join(ROOT, 'CHANGELOG.md'), 'utf8');
  const sec = extractChangelogSection(changelog, meta.version);
  assert.ok(sec.body.length > 20, 'current version changelog section must be populated');

  // README.md download links and single-step commands must stay in sync with version.json
  const readme = fs.readFileSync(path.join(ROOT, 'README.md'), 'utf8');
  assert.ok(readme.includes(`SFM-${meta.version}.zip`), 'README.md must link current ZIP');
  assert.ok(readme.includes(`SFM-${meta.version}.apk`), 'README.md must link current APK');
  assert.ok(readme.includes(`SFM-${meta.version}.sh`), 'README.md must link current single-step .sh');
  assert.ok(
    readme.includes(`sh /sdcard/Download/SFM-${meta.version}.sh check`),
    'README.md single-step shell commands must match current version'
  );
  assert.ok(
    readme.includes(`sh /sdcard/Download/SFM-${meta.version}.sh restore`),
    'README.md restore shell command must match current version'
  );
});

test('customize.sh is de-Termuxified, fixes P0 bugs, and drops 7777 permissions', () => {
  const sh = fs.readFileSync(path.join(ROOT, 'module/customize.sh'), 'utf8');
  assert.doesNotMatch(sh, /\r\n/, 'customize.sh must use LF line endings');
  assert.doesNotMatch(sh, /\bgoto\b/, 'customize.sh must not use invalid POSIX goto');
  assert.doesNotMatch(sh, /\b7777\b/, 'customize.sh must not set SUID/SGID world-writable 7777');
  assert.doesNotMatch(sh, /\$\{BUSYBOX\}/, 'customize.sh must use BOXPATH instead of undefined BUSYBOX');
  assert.doesNotMatch(sh, /pm clear me\.weishu\.kernelsu/, 'must not wipe KernelSU manager data');
  assert.doesNotMatch(sh, /pm clear me\.bmax\.apatch/, 'must not wipe APatch manager data');
  assert.doesNotMatch(sh, /com\.termux/, 'customize.sh must not depend on Termux');
  assert.doesNotMatch(sh, /\bdpkg\b/, 'customize.sh must not invoke dpkg');
  assert.doesNotMatch(sh, /\/usr\/bin\/aapt|\baapt\s+v\b/, 'customize.sh must not invoke external aapt');
  assert.match(sh, /sfm-daemon/, 'customize.sh must verify and run pure-Go sfm-daemon');
  assert.match(sh, /--gen-labels/, 'customize.sh must generate appLabels via sfm-daemon');
  assert.match(sh, /modulePath/, 'must persist modulePath for future incremental updates');
  assert.match(sh, /set_perm "\$\{DATADIR\}\/sfm-daemon" 0 0 0755/, 'sfm-daemon should be 0755');
  assert.match(sh, /set_perm "\$\{DATADIR\}\/src\/config\.yaml" 0 0 0600/, 'config.yaml should be 0600');
  assert.match(sh, /grep -Eq "\^\$1\[\[:space:\]\]"/, 'must match exact Android package name');
});

test('service.sh is de-Termuxified, ensures LOGDIR, and launches sfm-daemon', () => {
  const sh = fs.readFileSync(path.join(ROOT, 'module/service.sh'), 'utf8');
  assert.doesNotMatch(sh, /\r\n/, 'service.sh must use LF line endings');
  assert.doesNotMatch(sh, /(?:^|[;\s])\[\[\s/, 'service.sh must avoid [[ bashism under #!/bin/sh');
  assert.doesNotMatch(sh, /==/, 'service.sh must use POSIX = instead of ==');
  assert.doesNotMatch(sh, /com\.termux/, 'service.sh must not depend on Termux');
  assert.doesNotMatch(sh, /\bdpkg\b/, 'service.sh must not invoke dpkg');
  assert.doesNotMatch(sh, /\baapt\b/, 'service.sh must not invoke external aapt');
  assert.doesNotMatch(sh, /\/data\/adb\/sfm\/bundle|\$\{DATADIR\}\/bundle/, 'service.sh must not launch legacy Node bundle');
  assert.match(sh, /mkdir -p "\$\{LOGDIR\}"/, 'service.sh must ensure LOGDIR exists before redirecting stderr');
  assert.match(sh, /DAEMON_BIN="\$\{DATADIR\}\/sfm-daemon"/, 'service.sh must launch pure-Go sfm-daemon');
});

test('baseConfig.yaml replaces dead 404/v4 rule_set URLs and uses non-free-data default', () => {
  const yaml = fs.readFileSync(path.join(ROOT, 'module/sfm/src/baseConfig.yaml'), 'utf8');
  assert.doesNotMatch(yaml, /UptonEdward\/sing-geosite/, 'must not contain dead UptonEdward URLs');
  assert.doesNotMatch(yaml, /Yuu518\/sing-box-rules/, 'must not contain incompatible SRS v4 Yuu518 URLs');
  assert.doesNotMatch(yaml, /CHIZI-0618\/v2ray-rules-dat/, 'must upgrade outdated CHIZI-0618 URLs');

  const urls = yaml.match(/https:\/\/raw\.githubusercontent\.com\/[^\s]+/g) || [];
  assert.equal(urls.length, 11, 'all 11 remote rule_set URLs should be present');
  for (const u of urls) {
    assert.ok(u.startsWith('https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/'), `Expected MetaCubeX SRS v2 URL, got ${u}`);
  }

  assert.match(yaml, /default_mode:\s*规则模式-我不免流-FakeIP/, 'default_mode should be non-free-data FakeIP');
  assert.match(yaml, /tag: outbound-unknown[\s\S]*?detour: 本机直连/, 'outbound-unknown should detour via 本机直连');
});

test('built ZIP archive (if present in dist/) has clean entries, UTF-8 names, and safe modes', () => {
  const meta = JSON.parse(fs.readFileSync(path.join(ROOT, 'version.json'), 'utf8'));
  const zipPath = path.join(ROOT, 'dist', `SFM-${meta.version}.zip`);
  if (!fs.existsSync(zipPath)) return;

  const entries = readZip(fs.readFileSync(zipPath));
  assert.ok(entries.has('module.prop'));
  assert.ok(entries.has('customize.sh'));
  assert.ok(entries.has('service.sh'));
  assert.ok(entries.has('sfm/singBox'));
  if (meta.useGoDaemon) {
    assert.ok(!entries.has('sfm/bundle'), 'legacy Node sfm/bundle must be removed in P2-2');
    assert.ok(!entries.has('handle'), 'legacy Node handle must be removed in P2-2');
    assert.ok(!entries.has('sfm/converter'), 'legacy Node converter must be removed in P2-2');
    if (fs.existsSync(path.join(ROOT, 'dist', 'sfm-daemon')) || process.env.CI) {
      assert.ok(entries.has('sfm/sfm-daemon'), 'pure-Go sfm/sfm-daemon must be bundled');
      assert.equal(entries.get('sfm/sfm-daemon').mode & 0o777, 0o755, 'sfm-daemon must have 0755 permissions');
    }
  } else {
    assert.ok(entries.has('sfm/bundle'));
  }
  assert.ok(entries.has('sfm/src/baseConfig.yaml'));
  assert.ok(entries.has('sfm/src/maho/index.html.gz'));
  assert.ok(entries.has('sfm/src/maho/Initialization.js.gz'));
  if (fs.existsSync(path.join(ROOT, 'frontend', 'dist', 'index.html')) || process.env.CI) {
    const builtHtml = zlib.gunzipSync(entries.get('sfm/src/maho/index.html.gz').data).toString('utf8');
    assert.ok(
      builtHtml.includes(`<meta name="sfm-panel-version" content="${meta.version}">`),
      'built frontend index.html.gz must embed current sfm-panel-version'
    );
    assert.ok(!entries.has('sfm/src/maho/assets/index-Canb49GF.js.gz'), 'legacy 2024 prebuilt JS must be replaced');
    const jsAssets = [...entries.keys()].filter((k) => k.startsWith('sfm/src/maho/assets/') && k.endsWith('.js.gz'));
    assert.ok(jsAssets.length >= 2, 'built frontend must include compiled JS chunks');
    for (const k of jsAssets) {
      const jsText = zlib.gunzipSync(entries.get(k).data).toString('utf8');
      assert.doesNotMatch(jsText, /sourceMappingURL=data:/, `${k} must not embed bloated inline sourcemaps`);
    }
  }
  assert.ok(entries.has('sfm/src/log/'));
  assert.ok(entries.has('sfm/RuleProviders/大陆相关-域名.srs'));
  assert.ok(!entries.has('sfm/RuleProviders/哔哩哔哩-域名.srs'), 'unused legacy Bilibili SRS should be removed');

  const prop = entries.get('module.prop').data.toString('utf8');
  assert.match(prop, new RegExp(`^version=${meta.version.replace('.', '\\.')}$`, 'm'));
  assert.match(prop, new RegExp(`^versionCode=${meta.versionCode}$`, 'm'));
  if (meta.updateJson) {
    assert.match(prop, new RegExp(`^updateJson=${meta.updateJson.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`, 'm'));
  }

  for (const [name, e] of entries) {
    assert.notEqual(e.mode & 0o7777, 0o7777, `${name} must not have 7777 permissions`);
  }
});
