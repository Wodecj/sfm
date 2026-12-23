import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import zlib from 'node:zlib';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');

test('panel/index.html inline script parses cleanly and fixes refresh() + Blob storage', () => {
  const html = fs.readFileSync(path.join(ROOT, 'panel/index.html'), 'utf8');
  const m = html.match(/<script>([\s\S]*?)<\/script>\s*<\/body>/);
  assert.ok(m, 'inline script block must exist');

  // Verify JS syntax via vm.Script (throws SyntaxError if broken)
  new vm.Script(m[1], { filename: 'panel/index.html' });

  // Verify P0 fixes
  assert.match(m[1], /function refresh\(\)\{if\(view\)stagePaint\(\);else if\(draft\)update\(\);else render\(saved\)\}/);
  assert.match(m[1], /encodeCanvas/);
  assert.match(m[1], /createImageBitmap/);
  assert.match(m[1], /getBlobUrl/);
  assert.match(m[1], /if\(!gesture\|\|!current\)/);
  assert.doesNotMatch(html, /#app>:is\(\.outside,\.auth\)[^}]*backdrop-filter/, 'cards must stay crystal-clear without forced blur');

  // Verify panel version meta matches version.json and displays module/panel/core versions
  const meta = JSON.parse(fs.readFileSync(path.join(ROOT, 'version.json'), 'utf8'));
  const pv = html.match(/<meta\s+name="sfm-panel-version"\s+content="([^"]+)">/);
  assert.ok(pv, 'sfm-panel-version meta tag must exist');
  assert.equal(pv[1], meta.version, 'sfm-panel-version must match version.json');
  assert.match(m[1], /moduleVersion/);
  assert.match(m[1], /coreVersion/);
  assert.match(m[1], /panelVersion/);
  assert.match(m[1], /fontSize/);
  assert.match(m[1], /fontColor/);

  // Verify standalone frontend personalize module also implements custom font size & color
  const fePers = fs.readFileSync(path.join(ROOT, 'frontend/src/personalize.js'), 'utf8');
  const feCss = fs.readFileSync(path.join(ROOT, 'frontend/src/personalize.css'), 'utf8');
  assert.match(fePers, /fontSize/);
  assert.match(fePers, /fontColor/);
  assert.match(feCss, /--sfm-font-scale/);
  assert.match(feCss, /--sfm-font-color/);
});

test('panel/Initialization.js handles modern, unknown WebView, old, and IE UAs safely', () => {
  const code = fs.readFileSync(path.join(ROOT, 'panel/Initialization.js'), 'utf8');
  assert.doesNotMatch(code, /MSInpoutMethodContext/, 'typo must be fixed');

  const runWith = ({ ua, ie = false, confirmVal = true, hasFetch = true }) => {
    let alerted = '';
    let confirmed = '';
    const ctx = vm.createContext({
      navigator: { userAgent: ua },
      window: {
        MSInputMethodContext: ie ? {} : undefined,
        fetch: hasFetch ? () => {} : undefined,
      },
      document: { documentMode: ie ? 11 : undefined },
      alert: (msg) => { alerted = msg; },
      confirm: (msg) => { confirmed = msg; return confirmVal; },
    });
    vm.runInContext(code, ctx);
    return { alerted, confirmed };
  };

  // Modern Chrome passes silently
  const modern = runWith({ ua: 'Mozilla/5.0 Chrome/131.0.0.0 Safari/537.36' });
  assert.equal(modern.confirmed, '');

  // Unknown custom Android WebView UA with modern features must NOT crash (was TypeError before!)
  const unknown = runWith({ ua: 'CustomAndroidWebView/1.0' });
  assert.equal(unknown.confirmed, '');

  // Old Chrome triggers confirm with fixed wording
  const old = runWith({ ua: 'Mozilla/5.0 Chrome/90.0.0.0 Safari/537.36', confirmVal: true });
  assert.match(old.confirmed, /请升级您的浏览器/);

  // IE throws
  assert.throws(() => runWith({ ua: 'Trident/7.0', ie: true }), /IE/);
});

test('generated single-step panel upgrade script embeds valid gzipped assets and recognizes all historical versions', () => {
  const meta = JSON.parse(fs.readFileSync(path.join(ROOT, 'version.json'), 'utf8'));
  const shPath = path.join(ROOT, 'dist', `SFM-${meta.version}.sh`);
  if (!fs.existsSync(shPath)) return;

  const sh = fs.readFileSync(shPath, 'utf8');
  assert.doesNotMatch(sh, /\r\n/, 'generated .sh must use LF');

  // Must recognize every historical hash
  for (const h of meta.knownPanelHashes) {
    assert.ok(sh.includes(h.sha256), `Missing known panel hash ${h.id}`);
  }

  // Extract and decompress embedded index.html.gz payload
  const m1 = sh.match(/SFM_PAGE_END'\n([\s\S]*?)\nSFM_PAGE_END/);
  assert.ok(m1, 'embedded index.html.gz payload missing');
  const html = zlib.gunzipSync(Buffer.from(m1[1].replace(/\s+/g, ''), 'base64')).toString('utf8');
  assert.equal(html, fs.readFileSync(path.join(ROOT, 'panel/index.html'), 'utf8'));

  // Extract and decompress embedded Initialization.js.gz payload
  const m2 = sh.match(/SFM_INIT_END'\n([\s\S]*?)\nSFM_INIT_END/);
  assert.ok(m2, 'embedded Initialization.js.gz payload missing');
  const initJs = zlib.gunzipSync(Buffer.from(m2[1].replace(/\s+/g, ''), 'base64')).toString('utf8');
  assert.equal(initJs, fs.readFileSync(path.join(ROOT, 'panel/Initialization.js'), 'utf8'));
});
