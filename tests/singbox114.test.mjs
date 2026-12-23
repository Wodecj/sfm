import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { readZip } from '../scripts/zip-utils.mjs';
import { compileToSingBox114 } from '../backend/singbox114-compiler.mjs';
import { patchBundle } from '../backend/patch-bundle.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');

function findSingBoxBin() {
  if (process.env.SING_BOX_BIN && fs.existsSync(process.env.SING_BOX_BIN)) {
    return process.env.SING_BOX_BIN;
  }
  const winBin = path.join(ROOT, 'vendor', 'sing-box-win', 'sing-box-1.14.10-windows-amd64', 'sing-box.exe');
  if (process.platform === 'win32' && fs.existsSync(winBin)) return winBin;
  const linuxBin = path.join(ROOT, 'vendor', 'sing-box-linux', 'sing-box-1.14.10-linux-amd64', 'sing-box');
  if (process.platform === 'linux' && fs.existsSync(linuxBin)) return linuxBin;
  return null;
}

test('compileToSingBox114 converts PuerNya legacy schema into clean official sing-box 1.14 JSON', () => {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'sfm-c114-unit-'));
  try {
    fs.mkdirSync(path.join(tmpDir, 'ProxyProviders'), { recursive: true });
    fs.writeFileSync(
      path.join(tmpDir, 'ProxyProviders', 'subA.json'),
      '// header comment\n' +
        JSON.stringify({
          outbounds: [
            { tag: 'HK-01', type: 'anytls', server: 'hk.example.com', server_port: 443, password: 'pw', tls: { enabled: true, server_name: 'hk.example.com' } },
            { tag: 'US-02', type: 'trojan', server: 'us.example.com', server_port: 8443, password: 'pw2', tls: { enabled: true, server_name: 'us.example.com' } },
            { tag: 'WG-03', type: 'wireguard', server: '1.2.3.4', server_port: 51820, local_address: ['10.0.0.2/32'], private_key: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=', peer_public_key: 'BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=' },
          ],
        }),
      'utf8'
    );

    const legacy = {
      log: { disabled: false, level: 'error', timestamp: true },
      dns: {
        fakeip: { enabled: true, inet4_range: '28.0.0.0/8', inet6_range: 'fc00::/18', exclude_rule: { domain_keyword: ['ntp'] } },
        hosts: { '114.dns': ['114.114.114.114'], 'dns.pub': ['1.12.12.12'] },
        servers: [
          { tag: 'direct-dns', address: ['114.dns'], detour: '本机直连' },
          { tag: 'doh-dns', address: ['https://dns.pub/dns-query'], detour: '国外出口' },
          { tag: 'fakedns', address: 'fakeip' },
          { tag: 'nxdomain', address: 'rcode://success' },
        ],
        rules: [
          { outbound: ['本机直连'], server: 'direct-dns' },
          { domain_suffix: ['.ads.example'], server: 'nxdomain', rewrite_ttl: 0, disable_cache: true },
          { clash_mode: ['模式A', '模式B'], server: 'fakedns' },
        ],
        lazy_cache: true,
        mapping_override: true,
        independent_cache: true,
        reverse_mapping: true,
      },
      inbounds: [
        { tag: 'mixed', type: 'mixed', listen: '::', listen_port: 12306, sniff: true, sniff_override_destination: true, sniff_override_rules: [] },
      ],
      outbounds: [
        { tag: '本机直连', type: 'direct' },
        { tag: '流量拦截', type: 'block' },
        { tag: '域名解析', type: 'dns' },
        { tag: '国外出口', type: 'selector', providers: ['subA'], includes: ['HK|WG'], excludes: 'US', outbounds: [] },
        { tag: '空选择组', type: 'selector', outbounds: [] },
      ],
      outbound_providers: [
        { enabled: true, tag: 'subA', type: 'local', path: './ProxyProviders/subA.json' },
      ],
      route: {
        rule_set: [
          { tag: 'cn', type: 'remote', format: 'binary', path: './RuleProviders/cn.srs', url: 'https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-cn.srs', download_detour: '国外出口' },
        ],
        rules: [
          { protocol: 'dns', outbound: '域名解析' },
          { domain: ['bad.example'], outbound: '流量拦截' },
          { clash_mode: ['模式A', '模式B'], fake_ip: true, outbound: '国外出口' },
        ],
        final: '国外出口',
        concurrent_dial: false,
      },
      experimental: { cache_file: { enabled: true, path: './src/cache.db' } },
    };

    const out = compileToSingBox114(legacy, tmpDir);

    // Providers expanded, legacy fields removed
    assert.equal(out.outbound_providers, undefined);
    assert.ok(!out.outbounds.some((o) => o.type === 'dns' || o.type === 'block'));
    const foreign = out.outbounds.find((o) => o.tag === '国外出口');
    assert.deepEqual(foreign.outbounds, ['HK-01', 'WG-03']);
    const emptySel = out.outbounds.find((o) => o.tag === '空选择组');
    assert.deepEqual(emptySel.outbounds, ['本机直连']);

    // WireGuard migrated to endpoints
    assert.equal(out.endpoints.length, 1);
    assert.equal(out.endpoints[0].type, 'wireguard');
    assert.equal(out.endpoints[0].tag, 'WG-03');

    // DNS typed servers & no deprecated fields
    assert.equal(out.dns.fakeip, undefined);
    assert.equal(out.dns.hosts, undefined);
    assert.equal(out.dns.independent_cache, undefined);
    assert.ok(out.dns.servers.some((s) => s.type === 'hosts' && s.tag === 'sfm-hosts'));
    assert.ok(out.dns.servers.some((s) => s.tag === 'direct-dns' && s.type === 'udp' && s.server === '114.114.114.114' && s.detour === undefined));
    assert.ok(out.dns.servers.some((s) => s.tag === 'doh-dns' && s.type === 'https' && s.domain_resolver === 'sfm-hosts'));
    assert.ok(out.dns.servers.some((s) => s.tag === 'fakedns' && s.type === 'fakeip'));
    assert.ok(out.dns.rules.some((r) => r.action === 'predefined' && r.rcode === 'NOERROR'));
    assert.ok(!out.dns.rules.some((r) => Array.isArray(r.clash_mode)));
    assert.ok(!out.dns.rules.some((r) => r.outbound !== undefined));

    // Inbounds & Route rule actions
    assert.equal(out.inbounds[0].sniff, undefined);
    assert.equal(out.route.default_domain_resolver, 'direct-dns');
    assert.equal(out.route.concurrent_dial, undefined);
    assert.equal(out.route.rule_set[0].path, undefined);
    assert.equal(out.route.rule_set[0].download_detour, undefined);
    assert.deepEqual(out.route.rule_set[0].http_client, { detour: '国外出口' });
    assert.equal(out.route.rule_set[0].url, 'https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/cn.srs');
    assert.deepEqual(out.route.rules[0], { action: 'sniff' });
    assert.ok(out.route.rules.some((r) => r.action === 'hijack-dns' && r.outbound === undefined));
    assert.ok(out.route.rules.some((r) => r.action === 'reject' && r.outbound === undefined));
    assert.ok(out.route.rules.some((r) => Array.isArray(r.ip_cidr) && r.ip_cidr.includes('28.0.0.0/8')));
    assert.equal(out.experimental.cache_file.store_fakeip, true);
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
});

test('real sing-box v1.14.10 binary validates compiled baseConfig.yaml with zero errors and zero warnings', (t) => {
  const sbBin = findSingBoxBin();
  const baseZipPath = path.join(ROOT, 'vendor', 'SFM-202408160739.zip');
  if (!sbBin || !fs.existsSync(baseZipPath)) {
    t.skip('sing-box 1.14.10 test binary or base ZIP not available locally');
    return;
  }

  // Parse real module/sfm/src/baseConfig.yaml using patched sfm/bundle's embedded js-yaml via built-in check
  // Load baseConfig.yaml via small Node script reusing bundle's yaml parser or JSON fixture from bundle's built-in Qk
  const baseEntries = readZip(fs.readFileSync(baseZipPath));
  const patched = patchBundle(baseEntries.get('sfm/bundle').data.toString('utf8'), { version: '20261223.3' });

  // Verify patched bundle includes AnyTLS parsers & 1.14 compiler
  assert.ok(patched.includes('"anytls"'));
  assert.ok(patched.includes('sfmParseAnytlsUri'));
  assert.ok(patched.includes('sfmParseAnytlsClash'));
  assert.ok(patched.includes('sfmCompile114'));

  // Extract default Qk template directly by running a minimal isolated load? Better: test real baseConfig.yaml via real compiled box.json
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'sfm-real-sb114-'));
  try {
    fs.mkdirSync(path.join(tmpDir, 'ProxyProviders'), { recursive: true });
    fs.mkdirSync(path.join(tmpDir, 'RuleProviders'), { recursive: true });
    fs.mkdirSync(path.join(tmpDir, 'src', 'log'), { recursive: true });
    fs.mkdirSync(path.join(tmpDir, 'Dashboard'), { recursive: true });

    for (const f of fs.readdirSync(path.join(ROOT, 'module/sfm/RuleProviders'))) {
      fs.copyFileSync(path.join(ROOT, 'module/sfm/RuleProviders', f), path.join(tmpDir, 'RuleProviders', f));
    }
    for (const [k, v] of baseEntries) {
      if (k.startsWith('sfm/RuleProviders/') && k.endsWith('.srs')) {
        fs.writeFileSync(path.join(tmpDir, 'RuleProviders', path.basename(k)), v.data);
      }
    }

    // Write sample subscription with AnyTLS, VLESS Reality, Hysteria2, and WireGuard
    fs.writeFileSync(
      path.join(tmpDir, 'ProxyProviders', 'demo.json'),
      JSON.stringify({
        outbounds: [
          { tag: 'HK-AnyTLS', type: 'anytls', server: 'hk.example.com', server_port: 443, password: 'secret', tls: { enabled: true, server_name: 'hk.example.com' } },
          { tag: 'US-Reality', type: 'vless', server: 'us.example.com', server_port: 443, uuid: '11111111-1111-1111-1111-111111111111', flow: 'xtls-rprx-vision', tls: { enabled: true, server_name: 'www.microsoft.com', utls: { enabled: true, fingerprint: 'chrome' }, reality: { enabled: true, public_key: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA', short_id: 'abcd' } } },
          { tag: 'JP-Hy2', type: 'hysteria2', server: 'jp.example.com', server_port: 443, password: 'pass', tls: { enabled: true, server_name: 'jp.example.com' } },
          { tag: 'SG-WG', type: 'wireguard', server: '1.2.3.4', server_port: 51820, local_address: ['10.0.0.2/32'], private_key: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=', peer_public_key: 'BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=' },
        ],
      }),
      'utf8'
    );

    // Load real baseConfig.yaml using js-yaml via python3 if available, else construct matching structure
    const rawCfg = JSON.parse(
      execFileSync(
        process.platform === 'win32' ? 'python' : 'python3',
        [
          '-c',
          "import yaml, json, sys; print(json.dumps(yaml.safe_load(open(sys.argv[1], encoding='utf-8'))))",
          path.join(ROOT, 'module/sfm/src/baseConfig.yaml'),
        ],
        { encoding: 'utf8' }
      )
    );
    rawCfg.outbound_providers = [{ enabled: true, tag: 'demo', type: 'local', path: './ProxyProviders/demo.json' }];
    for (const ob of rawCfg.outbounds) {
      if (ob.tag === '国外出口') ob.providers = ['demo'];
    }

    const compiled = compileToSingBox114(rawCfg, tmpDir);
    if (process.platform === 'win32') {
      // default_mark is Linux-only (sfm/bundle's H4() strips it on win/mac)
      delete compiled.route.default_mark;
    }
    fs.writeFileSync(path.join(tmpDir, 'box.json'), JSON.stringify(compiled, null, 2), 'utf8');

    const output = execFileSync(sbBin, ['check', '-D', tmpDir, '-c', 'box.json'], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    assert.equal(output.trim(), '', `sing-box check should produce zero warnings, got: ${output}`);
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
});
