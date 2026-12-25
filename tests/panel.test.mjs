import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');

test('frontend/src/personalize.{js,css} keep clear cards, versions bar, and font customization', () => {
  const js = fs.readFileSync(path.join(ROOT, 'frontend/src/personalize.js'), 'utf8');
  const css = fs.readFileSync(path.join(ROOT, 'frontend/src/personalize.css'), 'utf8');
  assert.doesNotMatch(css, /#app\s*>\s*:is\(\.outside,\s*\.auth\)[^}]*backdrop-filter/, 'cards must stay crystal-clear without forced blur');
  for (const sym of ['moduleVersion', 'coreVersion', 'panelVersion', 'fontSize', 'fontColor', 'encodeCanvas', 'createImageBitmap', 'getBlobUrl']) {
    assert.match(js, new RegExp(sym), `personalize.js must contain ${sym}`);
  }
  assert.match(css, /--sfm-font-scale/);
  assert.match(css, /--sfm-font-color/);
});

test('frontend/src/components/CommonComponents/Textarea.vue removes v-html XSS and undefined handler', () => {
  const vue = fs.readFileSync(path.join(ROOT, 'frontend/src/components/CommonComponents/Textarea.vue'), 'utf8');
  assert.doesNotMatch(vue, /v-html/, 'Textarea.vue must not render raw HTML via v-html');
  assert.doesNotMatch(vue, /addBlank/, 'Textarea.vue must not reference undefined addBlank handler');
  assert.match(vue, /white-space:\s*pre-wrap/, 'mirror text must preserve newlines safely');
});

test('frontend/src/components/ClashWS.js drops closed connections, guards nulls, and cancels retries', () => {
  const ws = fs.readFileSync(path.join(ROOT, 'frontend/src/components/ClashWS.js'), 'utf8');
  assert.match(ws, /delete connectionsObj\[\s*id\s*\]/, 'must prune closed connections from connectionsObj');
  assert.match(ws, /Array\.isArray\(\s*data\?\.connections\s*\)/, 'must guard null connections array');
  assert.match(ws, /String\(\s*processPath\s*\|\|\s*''\s*\)/, 'must guard missing processPath');
  assert.match(ws, /clearInterval\(\s*retryTimer\s*\)/, 'must cancel retry timer on stopWS');
  assert.match(ws, /addEventListener\(\s*'error'/, 'must handle WebSocket error events');
});

test('frontend/src/lib/pfetch.js aborts timed-out requests, skips unsafe retries, and fixes empty JSON', () => {
  const code = fs.readFileSync(path.join(ROOT, 'frontend/src/lib/pfetch.js'), 'utf8');
  assert.match(code, /new AbortController\(\)/, 'pfetch must use AbortController for timeouts');
  assert.match(code, /method === 'GET' \|\| method === 'HEAD'/, 'default retries must only apply to GET/HEAD');
  assert.doesNotMatch(code, /contentType\.includes\( 'json' \)[\s\S]{0,80}return new FormData/, 'empty JSON must not return FormData');
});

test('frontend/public/Initialization.js handles modern, unknown WebView, old, and IE UAs safely', () => {
  const code = fs.readFileSync(path.join(ROOT, 'frontend/public/Initialization.js'), 'utf8');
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

  assert.equal(runWith({ ua: 'Mozilla/5.0 Chrome/131.0.0.0 Safari/537.36' }).confirmed, '');
  assert.equal(runWith({ ua: 'CustomAndroidWebView/1.0' }).confirmed, '');
  assert.match(runWith({ ua: 'Mozilla/5.0 Chrome/90.0.0.0 Safari/537.36', confirmVal: true }).confirmed, /请升级您的浏览器/);
  assert.throws(() => runWith({ ua: 'Trident/7.0', ie: true }), /IE/);
});

test('QuickNodeSelector supports search, recent, sorting, speedtest, auto-close, theme sync, and toggle', () => {
  const qn = fs.readFileSync(path.join(ROOT, 'frontend/src/components/Index/QuickNodeSelector.vue'), 'utf8');
  const sing = fs.readFileSync(path.join(ROOT, 'frontend/src/components/Index/SingBoxPart.vue'), 'utf8');
  const maho = fs.readFileSync(path.join(ROOT, 'frontend/src/components/EditMahoConfig.vue'), 'utf8');
  const common = fs.readFileSync(path.join(ROOT, 'frontend/src/components/ClashApiPart/CommonFunction.js'), 'utf8');

  // Core features
  for (const sym of [
    'sfm.quickNodes.v1',
    'encodeURIComponent(group)',
    'searchQuery',
    'recent',
    'low',
    'delay',
    'name',
    'default',
    'speedTestGroup',
    'closeSheet()',
    'Teleport to="body"',
    '--sfm-base',
    '--sfm-font-scale',
    '--sfm-font-color',
    'sfm-custom-color',
  ]) {
    assert.ok(qn.includes(sym), `QuickNodeSelector.vue must include ${sym}`);
  }
  assert.match(sing, /QuickNodeSelector/, 'SingBoxPart.vue must render QuickNodeSelector');
  assert.match(sing, /showQuickNodes/, 'SingBoxPart.vue must gate QuickNodeSelector on showQuickNodes');
  assert.match(maho, /showQuickNodes/, 'EditMahoConfig.vue must provide showQuickNodes toggle');
  assert.match(maho, /首页显示快捷节点/, 'EditMahoConfig.vue must label the toggle');
  assert.match(common, /recordQuickRecent/, 'CommonFunction.js must sync recent nodes on switch');
  assert.match(common, /\/proxies\/\$\{encodeURIComponent\(\s*group\s*\)\}/, 'CommonFunction.js must encodeURIComponent group name');
});

test('latency color thresholds and palette are unified across home quick nodes and outbound list', () => {
  const css = fs.readFileSync(path.join(ROOT, 'frontend/src/style.css'), 'utf8');
  assert.match(css, /--n-g:\s*#67c23a/);
  assert.match(css, /--n-y:\s*#d4b75c/);
  assert.match(css, /--n-o:\s*#e67f3c/);
  assert.match(css, /--n-red:\s*#f56c6c/);
  assert.match(css, /--n-r:\s*#888888/);

  for (const rel of [
    'frontend/src/components/ClashApiPart/PickupProxies/ProxyItem.vue',
    'frontend/src/components/ClashApiPart/PickupProxies/ProxySquare.vue',
    'frontend/src/components/Index/QuickNodeSelector.vue',
  ]) {
    const src = fs.readFileSync(path.join(ROOT, rel), 'utf8');
    assert.match(src, /<= 100/, `${rel} must use 0-100ms green threshold`);
    assert.match(src, /<= 200/, `${rel} must use 101-200ms yellow threshold`);
    assert.match(src, /<= 500/, `${rel} must use 201-500ms orange threshold`);
    assert.match(src, /> 500/, `${rel} must use >500ms red threshold`);
    assert.match(src, /--n-red/, `${rel} must reference --n-red variable`);
  }
});
