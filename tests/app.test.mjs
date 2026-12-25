import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { readZip } from '../scripts/zip-utils.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');

test('open-source Android companion app targets SDK 35 with loopback-only cleartext and native Photo Picker', () => {
  const manifest = fs.readFileSync(path.join(ROOT, 'android-app/AndroidManifest.xml'), 'utf8');
  assert.match(manifest, /package="webapp\.shenmi"/);
  assert.doesNotMatch(manifest, /android:version(Code|Name)=/, 'must not hardcode versionCode/versionName in AndroidManifest.xml');
  assert.match(manifest, /android:targetSdkVersion="35"/);
  assert.match(manifest, /android:networkSecurityConfig="@xml\/network_security_config"/);
  assert.doesNotMatch(manifest, /usesCleartextTraffic="true"/, 'must scope cleartext to loopback via network_security_config');

  const netSec = fs.readFileSync(path.join(ROOT, 'android-app/res/xml/network_security_config.xml'), 'utf8');
  assert.match(netSec, /cleartextTrafficPermitted="false"/);
  assert.match(netSec, /<domain[^>]*>127\.0\.0\.1<\/domain>/);

  const java = fs.readFileSync(path.join(ROOT, 'android-app/src/webapp/shenmi/MainActivity.java'), 'utf8');
  assert.match(java, /http:\/\/127\.0\.0\.1:23333/, 'must unify origin with KSU WebUI and browser');
  assert.match(java, /MediaStore\.ACTION_PICK_IMAGES/, 'must use Android 13+ native Photo Picker');
  assert.match(java, /Intent\.ACTION_GET_CONTENT/, 'must keep ACTION_GET_CONTENT fallback');
  assert.match(java, /setOnApplyWindowInsetsListener/, 'must handle Android 15 edge-to-edge system bar insets');
  assert.match(java, /setAllowFileAccess\(false\)/, 'must disable arbitrary file:// access');
  assert.ok(
    java.indexOf('setContentView(root);') < java.indexOf('applySystemBarAppearance();'),
    'applySystemBarAppearance must run after setContentView so DecorView is initialized'
  );
  assert.doesNotMatch(java, /window\.getInsetsController\(\)/, 'use decor.getWindowInsetsController() with null guard');

  const buildSh = fs.readFileSync(path.join(ROOT, 'android-app/build-apk.sh'), 'utf8');
  assert.match(buildSh, /--replace-version/, 'build-apk.sh must pass --replace-version to aapt2 link');
  assert.match(buildSh, /aapt2"\s+dump\s+badging/, 'build-apk.sh must verify actual APK versionCode/versionName');
});

test('built open-source APK (when present in dist/) is valid and embedded in module ZIP', () => {
  const meta = JSON.parse(fs.readFileSync(path.join(ROOT, 'version.json'), 'utf8'));
  const builtApk = path.join(ROOT, 'dist', 'base.apk');
  if (!fs.existsSync(builtApk)) return;

  const apkBuf = fs.readFileSync(builtApk);
  const apkEntries = readZip(apkBuf);
  assert.ok(apkEntries.has('AndroidManifest.xml'));
  assert.ok(apkEntries.has('classes.dex'));
  assert.ok(apkEntries.has('resources.arsc'));
  assert.ok(apkBuf.length < 300_000, `open-source minimal APK should stay lightweight, got ${apkBuf.length} bytes`);

  const zipPath = path.join(ROOT, 'dist', `SFM-${meta.version}.zip`);
  if (fs.existsSync(zipPath)) {
    const modEntries = readZip(fs.readFileSync(zipPath));
    assert.deepEqual(modEntries.get('base.apk').data, apkBuf, 'module ZIP must embed the freshly built open-source APK');
  }
});
