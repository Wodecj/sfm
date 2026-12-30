import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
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

  // update.json and CHANGELOG.md must stay in sync with version.json
  const upd = JSON.parse(fs.readFileSync(path.join(ROOT, 'update.json'), 'utf8'));
  assert.equal(upd.version, `v${meta.version}`);
  assert.equal(upd.versionCode, meta.versionCode);
  assert.equal(upd.zipUrl, `https://github.com/Wodecj/sfm/releases/download/v${meta.version}/SFM-${meta.version}.zip`);
  assert.match(upd.changelog, /^https:\/\/raw\.githubusercontent\.com\/Wodecj\/sfm\/main\/CHANGELOG\.md$/);

  const changelog = fs.readFileSync(path.join(ROOT, 'CHANGELOG.md'), 'utf8');
  const sec = extractChangelogSection(changelog, meta.version);
  assert.ok(sec.body.length > 20, 'current version changelog section must be populated');

  // README.md download links must stay in sync with version.json
  const readme = fs.readFileSync(path.join(ROOT, 'README.md'), 'utf8');
  assert.ok(readme.includes(`SFM-${meta.version}.zip`), 'README.md must link current ZIP');
  assert.ok(readme.includes(`SFM-${meta.version}.apk`), 'README.md must link current APK');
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
  assert.match(sh, /tail -n \+3/, 'customize.sh must prune old sfm.old backups');
  assert.match(sh, /date "\+%Y%m%d%H%M%S"/, 'backup timestamp must use second precision');
  assert.match(sh, /stage_upgrade/, 'customize.sh must stage and verify upgrade before swap');
  assert.match(sh, /rollback_upgrade/, 'customize.sh must implement full rollback on upgrade failure');
  assert.match(sh, /trap sfm_on_exit EXIT/, 'customize.sh must roll back on abnormal exit after swap');
  assert.match(sh, /\.sfm-backup-complete/, 'customize.sh must mark backup completeness');
  assert.match(sh, /\.pending_upgrade/, 'customize.sh must write deferred boot verification marker');
  assert.match(sh, /upgrade-failed\.log/, 'customize.sh must preserve failed upgrade run.log');
  assert.match(sh, /cp -pf "\$\{DATADIR\}\/singBox" "\$\{STAGE_DIR\}\/singBox"/, 'must preserve existing singBox binary');
  assert.doesNotMatch(sh, /\[ "\$base_item" = "singBox" \] && continue/, 'backup must include singBox binary');
  assert.match(sh, /if ! unzip -o/, 'customize.sh must abort cleanly on truncated/corrupt zip');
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
  assert.match(sh, /rollback_pending_upgrade/, 'service.sh must support boot-time rollback for deferred upgrades');
  assert.match(sh, /\.pending_upgrade/, 'service.sh must check .pending_upgrade marker');
  assert.match(sh, /upgrade-failed\.log/, 'service.sh must preserve failed upgrade run.log');
  assert.match(sh, /tail -n \+3/, 'service.sh must prune old sfm.old backups after healthy boot');
});

test('upgrade staging, rollback, and deferred boot rollback work under POSIX sh', (t) => {
  const shCheck = spawnSync('sh', ['-c', 'command -v awk >/dev/null && command -v sort >/dev/null'], { stdio: 'ignore' });
  if (shCheck.status !== 0 || process.platform === 'win32') {
    t.skip('POSIX sh behavioral test runs on Unix/CI');
    return;
  }

  // Syntax check real module scripts
  execFileSync('sh', ['-n', path.join(ROOT, 'module/customize.sh')]);
  execFileSync('sh', ['-n', path.join(ROOT, 'module/service.sh')]);

  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'sfm-rollback-test-'));
  try {
    const datadir = path.join(tmp, 'sfm');
    const modOld = path.join(tmp, 'mod-old');
    const modNew = path.join(tmp, 'mod-new');
    fs.mkdirSync(path.join(datadir, 'ProxyProviders'), { recursive: true });
    fs.mkdirSync(path.join(datadir, 'RuleProviders'), { recursive: true });
    fs.mkdirSync(path.join(datadir, 'Dashboard'), { recursive: true });
    fs.mkdirSync(path.join(datadir, 'src', 'FileProviders'), { recursive: true });
    fs.mkdirSync(path.join(datadir, 'src', 'maho-bg'), { recursive: true });
    fs.mkdirSync(path.join(datadir, 'src', 'log'), { recursive: true });
    fs.mkdirSync(modOld, { recursive: true });
    fs.mkdirSync(path.join(modNew, 'sfm', 'src'), { recursive: true });

    // Seed old working version with user data + custom file
    fs.writeFileSync(path.join(datadir, 'singBox'), '#!/bin/sh\necho old-singbox\n', { mode: 0o755 });
    fs.writeFileSync(
      path.join(datadir, 'sfm-daemon'),
      `#!/bin/sh\nif [ "$1" = "--version" ]; then echo "sfm-daemon old"; exit 0; fi\ntouch "${path.join(datadir, 'old-started')}"\nexit 0\n`,
      { mode: 0o755 }
    );
    fs.writeFileSync(path.join(datadir, 'box.json'), '{"ok":"old-box"}');
    fs.writeFileSync(path.join(datadir, 'ProxyProviders', 'sub.yaml'), 'old-sub');
    fs.writeFileSync(path.join(datadir, 'RuleProviders', 'custom.srs'), 'old-rule');
    fs.writeFileSync(path.join(datadir, 'Dashboard', 'index.html'), 'old-dash');
    fs.writeFileSync(path.join(datadir, 'src', 'config.yaml'), 'bindHost: 192.0.2.1\nauthorizationKey: secret\n');
    fs.writeFileSync(path.join(datadir, 'src', 'maho-bg', 'meta.json'), '{"bg":true}');
    fs.writeFileSync(path.join(datadir, 'src', 'custom-user-file.txt'), 'keep-me-on-rollback');
    fs.writeFileSync(path.join(datadir, 'src', 'appLabels.json'), '{}');
    fs.writeFileSync(path.join(datadir, 'src', 'modulePath'), `${modOld}\n`);
    fs.writeFileSync(path.join(modOld, 'module.prop'), 'id=SingBox_For_Magisk\nversion=20261225.2\nversionCode=30\n');

    // Seed incoming broken new version (passes --version but crashes on boot)
    fs.writeFileSync(path.join(modNew, 'sfm', 'singBox'), '#!/bin/sh\necho new-singbox\n', { mode: 0o755 });
    fs.writeFileSync(
      path.join(modNew, 'sfm', 'sfm-daemon'),
      '#!/bin/sh\nif [ "$1" = "--version" ]; then echo "sfm-daemon new"; exit 0; fi\necho "fatal boom" >&2\nexit 1\n',
      { mode: 0o755 }
    );

    // 1) Test service.sh boot-time rollback for deferred upgrade
    const backupDir = path.join(`${datadir}.old`, '20261225173000');
    fs.mkdirSync(path.dirname(backupDir), { recursive: true });
    fs.cpSync(datadir, backupDir, { recursive: true });
    fs.writeFileSync(path.join(backupDir, '.sfm-backup-complete'), 'complete=1\n');
    fs.writeFileSync(path.join(backupDir, '.sfm-old-module.prop'), 'id=SingBox_For_Magisk\nversion=20261225.2\nversionCode=30\n');

    // Simulate swapped broken new version + .pending_upgrade
    fs.writeFileSync(path.join(datadir, 'sfm-daemon'), '#!/bin/sh\necho "new crash" >&2\nexit 1\n', { mode: 0o755 });
    fs.rmSync(path.join(datadir, 'src', 'custom-user-file.txt'));
    fs.writeFileSync(path.join(datadir, '.pending_upgrade'), `backup_dir=${backupDir}\nmodule_path=${modOld}\n`);
    fs.writeFileSync(path.join(modOld, 'module.prop'), 'id=SingBox_For_Magisk\nversion=20261225.3\nversionCode=31\n');

    // Patch DATADIR and avoid killing unrelated processes during test
    const serviceSrc = fs.readFileSync(path.join(ROOT, 'module/service.sh'), 'utf8')
      .replace('DATADIR="/data/adb/sfm"', `DATADIR="${datadir}"`)
      .replaceAll('pidof sfm-daemon', 'test -n "$FAKE_ALIVE" && echo 999999')
      .replace(/kill "\$pid"/g, 'true')
      .replace(/kill -9 "\$pid"/g, 'true')
      .replace('nohup "${DAEMON_BIN}" --dir "${DATADIR}" >/dev/null 2>"${LOGDIR}/run.log" &', '"${DAEMON_BIN}" --dir "${DATADIR}" >/dev/null 2>"${LOGDIR}/run.log"');
    const testService = path.join(modOld, 'service.sh');
    fs.writeFileSync(testService, serviceSrc, { mode: 0o755 });

    // Run deferred-upgrade verification; new daemon exits 1 so service.sh must roll back
    execFileSync('sh', [testService], { stdio: 'pipe' });

    // Verify full rollback restored every old file, custom file, module.prop, and saved failure log
    assert.equal(fs.existsSync(path.join(datadir, '.pending_upgrade')), false, '.pending_upgrade must be cleared');
    assert.equal(fs.readFileSync(path.join(datadir, 'src', 'custom-user-file.txt'), 'utf8'), 'keep-me-on-rollback');
    assert.match(fs.readFileSync(path.join(datadir, 'sfm-daemon'), 'utf8'), /sfm-daemon old/);
    assert.match(fs.readFileSync(path.join(datadir, 'singBox'), 'utf8'), /old-singbox/);
    assert.match(fs.readFileSync(path.join(datadir, 'src', 'log', 'upgrade-failed.log'), 'utf8'), /new crash/);
    const rolledProp = fs.readFileSync(path.join(modOld, 'module.prop'), 'utf8');
    assert.match(rolledProp, /^version=20261225\.2$/m, 'module.prop must roll back to pre-upgrade version');
    assert.match(rolledProp, /\[新版本启动失败已自动回退\]/, 'module.prop description must indicate automatic rollback');
    assert.ok(fs.existsSync(path.join(datadir, 'old-started')), 'restored old daemon must be restarted after rollback');

    // 2) Test customize.sh make_backup_dir collision safety & stage_upgrade preserving singBox + user data
    const cust = fs.readFileSync(path.join(ROOT, 'module/customize.sh'), 'utf8');
    const helpersStart = cust.indexOf('copy_tree_contents() {');
    const helpersEnd = cust.indexOf('if [ -d "${DATADIR}" ]; then');
    assert.ok(helpersStart > 0 && helpersEnd > helpersStart, 'customize.sh helper functions must exist');
    const harness = [
      '#!/bin/sh',
      `DATADIR="${datadir}"`,
      `BACKUP_ROOT="${datadir}.old"`,
      `MODPATH="${modNew}"`,
      'TIMESTAMP="20261225180000"',
      'BOXPATH=""',
      'STAGE_DIR=""',
      'BACKUP_DIR=""',
      'UPGRADE_SWAPPED=0',
      'UPGRADE_COMMITTED=0',
      'UPGRADE_ROLLED_BACK=0',
      `OLD_MODULEPATH="${modOld}"`,
      'ui_print() { :; }',
      'abort() { echo "ABORT:$1" >&2; exit 1; }',
      'set_perm() { chmod "$4" "$1"; }',
      'set_perm_recursive() { find "$1" -type d -exec chmod "$4" {} +; find "$1" -type f -exec chmod "$5" {} +; }',
      'is_maho_running() { return 1; }',
      'kill_maho() { :; }',
      cust.slice(helpersStart, helpersEnd).replace('"${BOXPATH}" sort', 'sort'),
      'b1=$(make_backup_dir); mkdir -p "$b1"',
      'b2=$(make_backup_dir); mkdir -p "$b2"',
      '[ "$b1" != "$b2" ] || abort "backup dirs collided"',
      'stage_upgrade || abort "stage_upgrade failed"',
      'trap - EXIT',
      'printf "%s" "$STAGE_DIR" > "' + path.join(tmp, 'stage_path') + '"',
    ].join('\n');
    const harnessPath = path.join(tmp, 'harness.sh');
    fs.writeFileSync(harnessPath, harness, { mode: 0o755 });
    execFileSync('sh', [harnessPath], { stdio: 'pipe' });

    const stageDir = fs.readFileSync(path.join(tmp, 'stage_path'), 'utf8').trim();
    assert.match(fs.readFileSync(path.join(stageDir, 'singBox'), 'utf8'), /old-singbox/, 'old singBox must be preserved');
    assert.match(fs.readFileSync(path.join(stageDir, 'singBox.new'), 'utf8'), /new-singbox/, 'new singBox must be staged as singBox.new');
    assert.equal(fs.readFileSync(path.join(stageDir, 'ProxyProviders', 'sub.yaml'), 'utf8'), 'old-sub', 'non-json provider files must be preserved');
    assert.equal(fs.readFileSync(path.join(stageDir, 'RuleProviders', 'custom.srs'), 'utf8'), 'old-rule');
    assert.equal(fs.readFileSync(path.join(stageDir, 'Dashboard', 'index.html'), 'utf8'), 'old-dash');
    assert.equal(fs.readFileSync(path.join(stageDir, 'src', 'maho-bg', 'meta.json'), 'utf8'), '{"bg":true}');
    assert.match(fs.readFileSync(path.join(stageDir, 'sfm-daemon'), 'utf8'), /sfm-daemon new/);
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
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

test('unified-delay patch and maintenance docs are present and valid', () => {
  const patch = fs.readFileSync(path.join(ROOT, 'patches/sing-box-unified-delay.patch'), 'utf8');
  assert.match(patch, /common\/urltest\/urltest\.go/, 'patch must target common/urltest/urltest.go');
  assert.match(patch, /SFM_UNIFIED_DELAY/, 'patch must be gated by SFM_UNIFIED_DELAY env var');
  assert.match(patch, /net\.ErrClosed/, 'patch must guard against opening a second socket');

  const doc = fs.readFileSync(path.join(ROOT, 'patches/README.md'), 'utf8');
  assert.match(doc, /升级 `sing-box` 大版本/, 'patches/README.md must document sing-box upgrade checklist');

  const mahoUi = fs.readFileSync(path.join(ROOT, 'frontend/src/components/EditMahoConfig.vue'), 'utf8');
  assert.match(mahoUi, /unifiedDelay/, 'EditMahoConfig.vue must expose unifiedDelay toggle');
});
