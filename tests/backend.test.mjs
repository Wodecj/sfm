import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import net from 'node:net';
import path from 'node:path';
import http from 'node:http';
import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { readZip } from '../scripts/zip-utils.mjs';
import { patchBundle, patchHandle } from '../backend/patch-bundle.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');
const BASE_ZIP = path.join(ROOT, 'vendor', 'SFM-202408160739.zip');

function getFreePort() {
  return new Promise((resolve, reject) => {
    const s = net.createServer();
    s.listen(0, '127.0.0.1', () => {
      const { port } = s.address();
      s.close(() => resolve(port));
    });
    s.on('error', reject);
  });
}

function httpReq({ port, method = 'GET', reqPath = '/', headers = {}, body = null }) {
  return new Promise((resolve, reject) => {
    const req = http.request(
      { host: '127.0.0.1', port, method, path: reqPath, headers },
      (res) => {
        const chunks = [];
        res.on('data', (c) => chunks.push(c));
        res.on('end', () => {
          resolve({
            status: res.statusCode,
            headers: res.headers,
            text: Buffer.concat(chunks).toString('utf8'),
          });
        });
      }
    );
    req.on('error', reject);
    if (body !== null) req.write(body);
    req.end();
  });
}

async function waitForServer(port, timeoutMs = 8000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const res = await httpReq({ port, reqPath: '/api/' });
      if (res.status === 401 || res.status === 200) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 120));
  }
  throw new Error(`Backend server on port ${port} did not become ready in time`);
}

test('P1 backend patcher strips sourcemap and fixes all static security/bug/polling patterns', (t) => {
  if (!fs.existsSync(BASE_ZIP)) {
    t.skip('Base ZIP not present in vendor/');
    return;
  }
  const meta = JSON.parse(fs.readFileSync(path.join(ROOT, 'version.json'), 'utf8'));
  const entries = readZip(fs.readFileSync(BASE_ZIP));
  const rawBundle = entries.get('sfm/bundle').data.toString('utf8');
  const rawHandle = entries.get('handle').data.toString('utf8');

  const patched = patchBundle(rawBundle, { version: meta.version });
  const patchedHandle = patchHandle(rawHandle);

  // Sourcemap stripped (~1.16 MiB saved)
  assert.ok(!patched.includes('//# sourceMappingURL='), 'sourcemap must be stripped from bundle');
  assert.ok(patched.length < rawBundle.length - 1_000_000, 'bundle must shrink by >1MB');
  assert.ok(!patchedHandle.includes('//# sourceMappingURL='), 'sourcemap must be stripped from handle');

  // Security & bug regressions eliminated
  assert.ok(!patched.includes('chmod 7777'), 'chmod 7777 must be removed from bundle');
  assert.ok(patched.includes('chmod 0755'), 'bundle must use chmod 0755');
  assert.ok(!patched.includes('for(let n of n.fallback_rules)'), 'DnsServerDetail ReferenceError fixed');
  assert.ok(!patched.includes('delete tempObj[t]'), 'DnsFakeIP tempObj ReferenceError fixed');
  const patchedWithoutMigrationTable = patched.replace(/const migrateLegacyRuleSetUrl\s*=[\s\S]*?return u;\s*\};/, '');
  assert.ok(!patchedWithoutMigrationTable.includes('UptonEdward/sing-geosite'), '404 UptonEdward URLs removed from default template');
  assert.ok(!patchedWithoutMigrationTable.includes('Yuu518/sing-box-rules'), 'incompatible v4 Yuu518 URL removed from default template');
  assert.ok(!patched.includes('/data/data/com.termux/files/usr/bin/ps'), '1s ps execSync polling removed');
  assert.ok(!patched.includes('ip address | grep -w inet'), '500ms ip address execSync polling removed');
  assert.ok(patched.includes('t.listen(parseInt(r,10),sfmBindHost,e)'), 'must bind to real bindHost');
});

test('P1 patched backend live HTTP integration: bindHost, CORS, auth, DNS/FakeIP bug fixes, background API', async (t) => {
  if (!fs.existsSync(BASE_ZIP)) {
    t.skip('Base ZIP not present in vendor/');
    return;
  }

  const meta = JSON.parse(fs.readFileSync(path.join(ROOT, 'version.json'), 'utf8'));
  const entries = readZip(fs.readFileSync(BASE_ZIP));
  const patched = patchBundle(entries.get('sfm/bundle').data.toString('utf8'), { version: meta.version });

  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'sfm-p1-test-'));
  let child = null;

  try {
    fs.mkdirSync(path.join(tmpDir, 'src', 'log'), { recursive: true });
    fs.mkdirSync(path.join(tmpDir, 'src', 'maho'), { recursive: true });
    fs.mkdirSync(path.join(tmpDir, 'ProxyProviders'), { recursive: true });
    fs.mkdirSync(path.join(tmpDir, 'RuleProviders'), { recursive: true });
    fs.writeFileSync(path.join(tmpDir, 'bundle'), patched, 'utf8');
    fs.writeFileSync(path.join(tmpDir, 'singBox.exe'), '', 'utf8');
    fs.writeFileSync(path.join(tmpDir, 'singBox'), '', 'utf8');
    fs.writeFileSync(path.join(tmpDir, 'src', 'maho', 'index.html'), '<html>ok</html>', 'utf8');
    fs.copyFileSync(path.join(ROOT, 'module/sfm/src/baseConfig.yaml'), path.join(tmpDir, 'src', 'baseConfig.yaml'));
    fs.writeFileSync(
      path.join(tmpDir, 'src', 'config.yaml'),
      [
        'apMode:',
        '  enabled: false',
        '  compatibilityMode: true',
        'startWithSingBox: false',
        'bindHost: 127.0.0.1',
        'authorizationKey: node',
        'autoDownSub: false',
        'autoDownGeo:',
        '  enabled: false',
        '  lastDownTime: 0',
        'ipv6: true',
        'immediateProtect: false',
        '',
      ].join('\n'),
      'utf8'
    );

    const port = await getFreePort();
    child = spawn(process.execPath, [path.join(tmpDir, 'bundle')], {
      cwd: tmpDir,
      env: { ...process.env, SFM_PORT: String(port) },
      stdio: 'pipe',
    });

    await waitForServer(port);

    // 1. Auth required
    const unauth = await httpReq({ port, reqPath: '/api/maho' });
    assert.equal(unauth.status, 401);

    // 2. Strict CORS blocks third-party origin, allows loopback origin
    const evilCors = await httpReq({
      port,
      reqPath: '/api/maho',
      headers: { Origin: 'https://evil.example', authorization: 'node' },
    });
    assert.equal(evilCors.status, 200);
    assert.equal(evilCors.headers['access-control-allow-origin'], undefined, 'evil Origin must NOT receive ACAO header');

    const localCors = await httpReq({
      port,
      reqPath: '/api/maho',
      headers: { Origin: `http://localhost:${port}`, authorization: 'node' },
    });
    assert.equal(localCors.status, 200);
    assert.equal(localCors.headers['access-control-allow-origin'], `http://localhost:${port}`);

    // 3. /api/maho reports new version and defaultPassword=true
    const info = JSON.parse(localCors.text);
    assert.equal(info.version, meta.version);
    assert.equal(info.defaultPassword, true);

    // 4. Background persistence API CRUD (GET empty -> PUT with 1x1 PNG -> GET -> DELETE -> GET empty)
    const bgEmpty = await httpReq({
      port,
      reqPath: '/api/maho/background',
      headers: { authorization: 'node' },
    });
    assert.equal(bgEmpty.status, 200);
    assert.equal(JSON.parse(bgEmpty.text).empty, true);

    const tinyPng =
      'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==';
    const bgPut = await httpReq({
      port,
      method: 'PUT',
      reqPath: '/api/maho/background',
      headers: { authorization: 'node', 'Content-Type': 'application/json' },
      body: JSON.stringify({ theme: 4, veil: 22, glass: 70, mode: 'fill', x: 0.4, y: 0.6, z: 1.5, w: 1, h: 1, image: tinyPng }),
    });
    assert.equal(bgPut.status, 200);
    assert.equal(JSON.parse(bgPut.text).ok, true);

    const bgGet = await httpReq({
      port,
      reqPath: '/api/maho/background',
      headers: { authorization: 'node' },
    });
    assert.equal(bgGet.status, 200);
    const bgData = JSON.parse(bgGet.text);
    assert.equal(bgData.empty, false);
    assert.equal(bgData.theme, 4);
    assert.equal(bgData.veil, 22);
    assert.equal(bgData.image, tinyPng);

    const bgDel = await httpReq({
      port,
      method: 'DELETE',
      reqPath: '/api/maho/background',
      headers: { authorization: 'node' },
    });
    assert.equal(bgDel.status, 204);

    // 5. Bug fix verification: PUT /api/box/dns/fakeip with empty inet6_range must NOT throw tempObj ReferenceError
    const fakeipRes = await httpReq({
      port,
      method: 'PUT',
      reqPath: '/api/box/dns/fakeip',
      headers: { authorization: 'node', 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled: true, inet4_range: '28.0.0.0/8', inet6_range: '' }),
    });
    assert.equal(fakeipRes.status, 204, `Expected 204 for empty inet6_range, got ${fakeipRes.status}: ${fakeipRes.text}`);

    // 6. Bug fix verification: DELETE /api/box/dns/servers/0 must NOT throw fallback_rules ReferenceError
    const dnsDel = await httpReq({
      port,
      method: 'DELETE',
      reqPath: '/api/box/dns/servers/0',
      headers: { authorization: 'node' },
    });
    assert.equal(dnsDel.status, 200, `Expected 200 deleting DNS server, got ${dnsDel.status}: ${dnsDel.text}`);

    // 7. Bug fix verification: negative/NaN :id bounds rejected cleanly
    const negId = await httpReq({
      port,
      reqPath: '/api/subs/list/-1',
      headers: { authorization: 'node' },
    });
    assert.equal(negId.status, 500);
    assert.match(negId.text, /ID 不合法/);
  } finally {
    if (child) {
      child.kill();
      await new Promise((r) => child.once('exit', r));
    }
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
});
