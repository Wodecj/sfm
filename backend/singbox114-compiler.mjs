import fs from 'node:fs';
import path from 'node:path';

/**
 * Compiles SFM's panel/baseConfig.yaml model (legacy PuerNya sing-box 1.10-alpha schema)
 * into clean, deprecation-free official SagerNet/sing-box 1.14+ JSON.
 *
 * Designed to be completely self-contained so it can run both directly in Node tests
 * and inlined into sfm/bundle right before writing box.json.
 */
export function compileToSingBox114(rawConfig, baseDir, fsMod = fs, pathMod = path) {
  const cfg = JSON.parse(JSON.stringify(rawConfig || {}));

  const isIpLiteral = (s) => {
    if (typeof s !== 'string' || !s) return false;
    const h = s.replace(/^\[|\]$/g, '');
    if (/^(\d{1,3}\.){3}\d{1,3}$/.test(h)) return true;
    if (h.includes(':') && /^[0-9a-fA-F:]+$/.test(h)) return true;
    return false;
  };

  const toArr = (v) => (v === undefined || v === null ? [] : Array.isArray(v) ? v : [v]);

  const expandClashModes = (rule) => {
    if (!Array.isArray(rule.clash_mode)) return [rule];
    if (rule.clash_mode.length === 0) {
      const copy = { ...rule };
      delete copy.clash_mode;
      return [copy];
    }
    return rule.clash_mode.map((m) => ({ ...rule, clash_mode: m }));
  };

  // --- 1. Capture FakeIP & Hosts metadata before transforming DNS ---
  const fakeipCfg = cfg.dns && typeof cfg.dns.fakeip === 'object' ? cfg.dns.fakeip : null;
  const fakeipEnabled = Boolean(fakeipCfg && fakeipCfg.enabled === true);
  const inet4Range = (fakeipCfg && fakeipCfg.inet4_range) || '28.0.0.0/8';
  const inet6Range = (fakeipCfg && fakeipCfg.inet6_range) || 'fc00::/18';
  const fakeipExclude = fakeipCfg && typeof fakeipCfg.exclude_rule === 'object' ? fakeipCfg.exclude_rule : null;

  const rawHosts = cfg.dns && typeof cfg.dns.hosts === 'object' && cfg.dns.hosts ? cfg.dns.hosts : {};
  const normalizedHosts = {};
  for (const [k, v] of Object.entries(rawHosts)) {
    const arr = toArr(v).filter((x) => typeof x === 'string' && x.length > 0);
    if (arr.length > 0) normalizedHosts[k] = arr;
  }

  // --- 2. Outbounds & Provider Expansion ---
  const rawOutbounds = Array.isArray(cfg.outbounds) ? cfg.outbounds : [];
  const dnsOutTags = new Set();
  const blockOutTags = new Set();
  let directTag = '';

  const baseOutbounds = [];
  for (const ob of rawOutbounds) {
    if (!ob || typeof ob !== 'object' || ob.enabled === false) continue;
    if (ob.type === 'dns') {
      if (ob.tag) dnsOutTags.add(ob.tag);
      continue;
    }
    if (ob.type === 'block') {
      if (ob.tag) blockOutTags.add(ob.tag);
      continue;
    }
    if (ob.type === 'direct' && !directTag && ob.tag) {
      directTag = ob.tag;
    }
    const cleanOb = { ...ob };
    delete cleanOb.enabled;
    delete cleanOb.loop;
    delete cleanOb.notice;
    baseOutbounds.push(cleanOb);
  }

  if (!directTag) {
    directTag = 'direct';
    baseOutbounds.unshift({ tag: directTag, type: 'direct' });
  }

  const usedTags = new Set(baseOutbounds.map((o) => o.tag).filter(Boolean));
  const providerNodesMap = new Map();
  const expandedNodes = [];
  const wireguardEndpoints = [];

  const rawProviders = Array.isArray(cfg.outbound_providers) ? cfg.outbound_providers : [];
  for (const prov of rawProviders) {
    if (!prov || typeof prov !== 'object' || prov.enabled === false) continue;
    const provTag = prov.tag || prov.name;
    if (!provTag) continue;
    const relPath = prov.path || `./ProxyProviders/${provTag}.json`;
    const absPath = pathMod.resolve(baseDir, relPath);
    let nodes = [];
    try {
      if (fsMod.existsSync(absPath)) {
        const txt = fsMod.readFileSync(absPath, 'utf8').replace(/^\s*\/\/.*$/gm, '').trim();
        if (txt) {
          const parsed = JSON.parse(txt);
          nodes = Array.isArray(parsed) ? parsed : Array.isArray(parsed.outbounds) ? parsed.outbounds : [];
        }
      }
    } catch {
      nodes = [];
    }

    const override = prov.outbound_override && typeof prov.outbound_override === 'object' ? prov.outbound_override : null;
    const provAccepted = [];

    for (const rawNode of nodes) {
      if (!rawNode || typeof rawNode !== 'object' || !rawNode.type || !rawNode.tag) continue;
      if (rawNode.type === 'dns' || rawNode.type === 'block') continue;

      const node = { ...rawNode };
      delete node.enabled;
      delete node.notice;
      delete node.store_last_ip;

      if (override) {
        if (override.tcp_fast_open !== undefined) node.tcp_fast_open = override.tcp_fast_open;
        if (override.detour) node.detour = override.detour;
      }
      // Clean deprecated empty domain_strategy
      if (node.domain_strategy === '') delete node.domain_strategy;

      // Ensure unique tag across all outbounds
      let tag = String(node.tag);
      if (usedTags.has(tag)) {
        let idx = 2;
        while (usedTags.has(`${tag}#${idx}`)) idx++;
        tag = `${tag}#${idx}`;
        node.tag = tag;
      }
      usedTags.add(tag);

      // Migrate legacy wireguard outbound to sing-box 1.14 endpoint format
      if (node.type === 'wireguard') {
        const ep = {
          type: 'wireguard',
          tag: node.tag,
          address: toArr(node.local_address || node.address),
          private_key: node.private_key,
          peers: node.peers || [
            {
              address: node.server,
              port: node.server_port,
              public_key: node.peer_public_key,
              ...(node.pre_shared_key ? { pre_shared_key: node.pre_shared_key } : {}),
              ...(Array.isArray(node.reserved) && node.reserved.length ? { reserved: node.reserved } : {}),
              allowed_ips: ['0.0.0.0/0', '::/0'],
            },
          ],
          ...(node.mtu ? { mtu: node.mtu } : {}),
        };
        wireguardEndpoints.push(ep);
      } else {
        expandedNodes.push(node);
      }
      provAccepted.push({ tag: node.tag, type: node.type, port: node.server_port || 0 });
    }
    providerNodesMap.set(provTag, provAccepted);
  }

  const matchPortFilter = (port, filters) => {
    if (!filters.length) return true;
    const p = Number(port) || 0;
    for (const f of filters) {
      const s = String(f).trim();
      if (!s) continue;
      if (s.includes('-')) {
        const [lo, hi] = s.split('-').map((n) => parseInt(n, 10));
        if (p >= (lo || 0) && p <= (hi || 65535)) return true;
      } else if (p === parseInt(s, 10)) {
        return true;
      }
    }
    return false;
  };

  const filterNodes = (candidates, ob) => {
    const includes = toArr(ob.includes).filter(Boolean).map((pat) => {
      try { return new RegExp(pat); } catch { return null; }
    }).filter(Boolean);
    let excludeRe = null;
    if (typeof ob.excludes === 'string' && ob.excludes.trim()) {
      try { excludeRe = new RegExp(ob.excludes); } catch {}
    }
    const types = new Set(toArr(ob.types).filter(Boolean));
    const ports = toArr(ob.ports).filter((x) => x !== undefined && x !== '');

    return candidates.filter((n) => {
      if (types.size > 0 && !types.has(n.type)) return false;
      if (!matchPortFilter(n.port, ports)) return false;
      if (excludeRe && excludeRe.test(n.tag)) return false;
      if (includes.length > 0 && !includes.some((re) => re.test(n.tag))) return false;
      return true;
    });
  };

  // Resolve selector / urltest outbounds
  for (const ob of baseOutbounds) {
    if (ob.type !== 'selector' && ob.type !== 'urltest') continue;

    let list = toArr(ob.outbounds).filter((t) => typeof t === 'string' && !dnsOutTags.has(t) && !blockOutTags.has(t));

    let candidates = [];
    if (ob.use_all_providers === true || ob.providers === 'all') {
      for (const arr of providerNodesMap.values()) candidates.push(...arr);
    } else {
      for (const pTag of toArr(ob.providers)) {
        if (providerNodesMap.has(pTag)) candidates.push(...providerNodesMap.get(pTag));
      }
    }

    if (candidates.length > 0) {
      const matched = filterNodes(candidates, ob).map((n) => n.tag);
      for (const t of matched) {
        if (!list.includes(t)) list.push(t);
      }
    }

    delete ob.providers;
    delete ob.use_all_providers;
    delete ob.includes;
    delete ob.excludes;
    delete ob.types;
    delete ob.ports;

    // Filter to tags that actually exist
    list = list.filter((t) => usedTags.has(t));
    if (list.length === 0) {
      list = [directTag];
    }
    ob.outbounds = list;
    if (ob.default && !list.includes(ob.default)) {
      delete ob.default;
    }
  }

  cfg.outbounds = [...baseOutbounds, ...expandedNodes];
  delete cfg.outbound_providers;

  if (wireguardEndpoints.length > 0) {
    cfg.endpoints = [...(Array.isArray(cfg.endpoints) ? cfg.endpoints : []), ...wireguardEndpoints];
  }

  const validOutboundTags = new Set([
    ...cfg.outbounds.map((o) => o.tag).filter(Boolean),
    ...wireguardEndpoints.map((e) => e.tag).filter(Boolean),
  ]);

  // --- 3. Migrate DNS to official sing-box 1.14 typed servers & rules ---
  const dnsServers = [];
  const rcodeServerTags = new Set();
  const fakeipServerTags = new Set();
  const hostsServerTag = 'sfm-hosts';
  const hasHosts = Object.keys(normalizedHosts).length > 0;

  if (hasHosts) {
    dnsServers.push({
      tag: hostsServerTag,
      type: 'hosts',
      predefined: normalizedHosts,
    });
  }

  const parseLegacyDnsServer = (s) => {
    const rawAddr = Array.isArray(s.address) ? s.address.find((x) => typeof x === 'string' && x.trim()) : s.address;
    if (!rawAddr || typeof rawAddr !== 'string') return null;
    const addr = rawAddr.trim();

    if (addr === 'fakeip') {
      fakeipServerTags.add(s.tag);
      if (!fakeipEnabled) return null;
      return {
        tag: s.tag,
        type: 'fakeip',
        inet4_range: inet4Range,
        inet6_range: inet6Range,
      };
    }

    if (addr.startsWith('rcode://')) {
      rcodeServerTags.add(s.tag);
      return null;
    }

    if (addr === 'local') {
      return { tag: s.tag, type: 'local' };
    }

    let type = 'udp';
    let server = addr;
    let serverPort = undefined;
    let pathVal = undefined;

    if (/^[a-z0-9+.-]+:\/\//i.test(addr)) {
      const u = new URL(addr);
      const proto = u.protocol.replace(':', '').toLowerCase();
      if (proto === 'https' || proto === 'tls' || proto === 'tcp' || proto === 'udp' || proto === 'quic' || proto === 'h3') {
        type = proto;
      } else if (proto === 'dhcp') {
        return { tag: s.tag, type: 'dhcp' };
      }
      server = u.hostname.replace(/^\[|\]$/g, '');
      if (u.port) serverPort = parseInt(u.port, 10);
      if ((type === 'https' || type === 'h3') && u.pathname && u.pathname !== '/' && u.pathname !== '/dns-query') {
        pathVal = u.pathname;
      }
    } else {
      // Bare host or IP (e.g. "114.dns", "223.5.5.5", "1.1.1.1:53")
      const colonCount = (addr.match(/:/g) || []).length;
      if (colonCount === 1 && !addr.startsWith('[')) {
        const [h, p] = addr.split(':');
        server = h;
        serverPort = parseInt(p, 10);
      } else {
        server = addr.replace(/^\[|\]$/g, '');
      }
    }

    // For plain UDP/TCP alias hosts defined in dns.hosts (like 114.dns, pod.dns, router.dns),
    // resolve directly to the first IPv4/IP address so direct-dns needs no bootstrap resolver.
    if ((type === 'udp' || type === 'tcp') && !isIpLiteral(server) && normalizedHosts[server]) {
      const firstIp = normalizedHosts[server].find((ip) => isIpLiteral(ip));
      if (firstIp) server = firstIp;
    }

    const out = { tag: s.tag, type, server };
    if (serverPort && Number.isFinite(serverPort)) out.server_port = serverPort;
    if (pathVal) out.path = pathVal;

    // Detour: in sing-box 1.12+, omit detour when targeting direct outbound
    if (s.detour && s.detour !== directTag && validOutboundTags.has(s.detour)) {
      out.detour = s.detour;
    }

    return out;
  };

  const rawDnsServers = cfg.dns && Array.isArray(cfg.dns.servers) ? cfg.dns.servers : [];
  for (const s of rawDnsServers) {
    if (!s || typeof s !== 'object' || s.enabled === false || !s.tag) continue;
    if (s.type && !s.address) {
      const cleanS = { ...s };
      delete cleanS.enabled;
      delete cleanS.notice;
      if (cleanS.detour === directTag) delete cleanS.detour;
      dnsServers.push(cleanS);
      continue;
    }
    const parsed = parseLegacyDnsServer(s);
    if (parsed) dnsServers.push(parsed);
  }

  // Ensure at least one plain IP UDP bootstrap/direct resolver exists
  let directDnsTag = dnsServers.find((s) => s.type === 'udp' && isIpLiteral(s.server) && !s.detour)?.tag;
  if (!directDnsTag) {
    directDnsTag = 'sfm-direct-dns';
    dnsServers.unshift({ tag: directDnsTag, type: 'udp', server: '223.5.5.5' });
  }

  // Attach domain_resolver to any DNS server whose `server` is a hostname
  for (const s of dnsServers) {
    if (s.type === 'hosts' || s.type === 'fakeip' || s.type === 'local' || s.type === 'dhcp') continue;
    if (s.server && !isIpLiteral(s.server) && !s.domain_resolver) {
      s.domain_resolver = hasHosts && normalizedHosts[s.server] ? hostsServerTag : directDnsTag;
    }
  }

  const validDnsTags = new Set(dnsServers.map((s) => s.tag));

  // Build official sing-box 1.14 DNS rules
  const dnsRules = [];
  if (fakeipEnabled && fakeipExclude) {
    const exRule = { server: directDnsTag };
    for (const k of ['domain', 'domain_suffix', 'domain_keyword', 'domain_regex', 'rule_set']) {
      if (fakeipExclude[k] !== undefined) exRule[k] = fakeipExclude[k];
    }
    if (Object.keys(exRule).length > 1) {
      dnsRules.push(exRule);
    }
  }

  const rawDnsRules = cfg.dns && Array.isArray(cfg.dns.rules) ? cfg.dns.rules : [];
  for (const rule of rawDnsRules) {
    if (!rule || typeof rule !== 'object' || rule.enabled === false) continue;
    // `outbound` DNS rule was removed in sing-box 1.12+ (replaced by route.default_domain_resolver)
    if (rule.outbound !== undefined) continue;

    const clean = { ...rule };
    delete clean.enabled;
    delete clean.notice;
    delete clean.fallback_rules;
    delete clean.allow_fallthrough;
    delete clean.accept_result;

    if (typeof clean.server === 'string' && rcodeServerTags.has(clean.server)) {
      delete clean.server;
      delete clean.rewrite_ttl;
      delete clean.disable_cache;
      clean.action = 'predefined';
      clean.rcode = 'NOERROR';
      dnsRules.push(...expandClashModes(clean));
      continue;
    }

    if (typeof clean.server === 'string' && fakeipServerTags.has(clean.server)) {
      if (!fakeipEnabled || !validDnsTags.has(clean.server)) continue;
      if (!clean.query_type) clean.query_type = ['A', 'AAAA'];
      dnsRules.push(...expandClashModes(clean));
      continue;
    }

    if (clean.action) {
      dnsRules.push(...expandClashModes(clean));
      continue;
    }

    if (typeof clean.server === 'string' && validDnsTags.has(clean.server)) {
      dnsRules.push(...expandClashModes(clean));
    }
  }

  let dnsFinal = cfg.dns && typeof cfg.dns.final === 'string' && validDnsTags.has(cfg.dns.final) ? cfg.dns.final : '';
  if (!dnsFinal || fakeipServerTags.has(dnsFinal) || dnsFinal === hostsServerTag) {
    const preferred = dnsServers.find((s) => s.tag === 'proxy-nm') ||
      dnsServers.find((s) => s.tag !== hostsServerTag && s.type !== 'fakeip');
    dnsFinal = preferred ? preferred.tag : directDnsTag;
  }

  cfg.dns = {
    servers: dnsServers,
    rules: dnsRules,
    final: dnsFinal,
    ...(cfg.dns && cfg.dns.reverse_mapping !== undefined ? { reverse_mapping: cfg.dns.reverse_mapping } : {}),
  };

  // --- 4. Migrate Inbounds (strip deprecated sniff / sniff_override_* fields) ---
  if (Array.isArray(cfg.inbounds)) {
    cfg.inbounds = cfg.inbounds
      .filter((inb) => inb && typeof inb === 'object' && inb.enabled !== false)
      .map((inb) => {
        const clean = { ...inb };
        delete clean.enabled;
        delete clean.notice;
        delete clean.sniff;
        delete clean.sniff_override_destination;
        delete clean.sniff_override_rules;
        delete clean.domain_strategy;
        return clean;
      });
  }

  // --- 5. Migrate Route (rule actions, remote rule_set path strip, default_domain_resolver) ---
  const migrateLegacyRuleSetUrl = (raw) => {
    if (typeof raw !== 'string') return raw;
    const u = raw.trim();
    const metaBase = 'https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/';
    const exact = {
      'https://raw.githubusercontent.com/Yuu518/sing-box-rules/rule_set/rule_set_site/category-ads-all.srs': metaBase + 'geosite/category-ads-all.srs',
      'https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-geolocation-!cn.srs': metaBase + 'geosite/geolocation-!cn.srs',
      'https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-geolocation-!cn@cn.srs': metaBase + 'geosite/category-companies@cn.srs',
      'https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-cn.srs': metaBase + 'geosite/cn.srs',
      'https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-cn@!cn.srs': metaBase + 'geosite/category-companies@!cn.srs',
      'https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-apple.srs': metaBase + 'geosite/apple.srs',
      'https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-tiktok@!cn.srs': metaBase + 'geosite/tiktok@!cn.srs',
      'https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-bytedance.srs': metaBase + 'geosite/bytedance.srs',
      'https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-huya.srs': metaBase + 'geosite/huya.srs',
      'https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-douyu.srs': metaBase + 'geosite/douyu.srs',
    };
    if (exact[u]) return exact[u];
    for (const pfx of [
      'https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-',
      'https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-',
      'https://raw.githubusercontent.com/Yuu518/sing-box-rules/rule_set/rule_set_site/',
    ]) {
      if (u.startsWith(pfx) && u.endsWith('.srs')) return metaBase + 'geosite/' + u.slice(pfx.length);
    }
    for (const pfx of [
      'https://raw.githubusercontent.com/UptonEdward/sing-geoip/rule-set/geoip-',
      'https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geoip-',
      'https://raw.githubusercontent.com/Yuu518/sing-box-rules/rule_set/rule_set_ip/',
    ]) {
      if (u.startsWith(pfx) && u.endsWith('.srs')) return metaBase + 'geoip/' + u.slice(pfx.length);
    }
    return u;
  };

  if (cfg.route && typeof cfg.route === 'object') {
    delete cfg.route.notice;
    delete cfg.route.concurrent_dial;
    delete cfg.route.geoip;
    delete cfg.route.geosite;
    delete cfg.route.ip_rules;

    cfg.route.default_domain_resolver = directDnsTag;

    if (Array.isArray(cfg.route.rule_set)) {
      cfg.route.rule_set = cfg.route.rule_set
        .filter((rs) => rs && typeof rs === 'object' && rs.enabled !== false)
        .map((rs) => {
          const clean = { ...rs };
          delete clean.enabled;
          delete clean.notice;
          if (clean.type === 'remote') {
            // Official sing-box rejects `path` on remote rule_set (uses cache_file instead)
            delete clean.path;
            if (typeof clean.url === 'string') {
              clean.url = migrateLegacyRuleSetUrl(clean.url);
            }
            if (typeof clean.download_detour === 'string') {
              const det = clean.download_detour;
              delete clean.download_detour;
              if (det && det !== directTag && validOutboundTags.has(det) && !clean.http_client) {
                clean.http_client = { detour: det };
              }
            }
          }
          return clean;
        });
    }

    const cleanNestedRule = (r) => {
      if (!r || typeof r !== 'object') return r;
      const c = { ...r };
      delete c.enabled;
      delete c.notice;
      if (Array.isArray(c.rules)) {
        c.rules = c.rules.filter((x) => x && x.enabled !== false).map(cleanNestedRule);
      }
      return c;
    };

    const routeRules = [{ action: 'sniff' }];
    const rawRouteRules = Array.isArray(cfg.route.rules) ? cfg.route.rules : [];

    for (const r of rawRouteRules) {
      if (!r || typeof r !== 'object' || r.enabled === false) continue;
      const clean = cleanNestedRule(r);

      if (clean.outbound && dnsOutTags.has(clean.outbound)) {
        delete clean.outbound;
        clean.action = 'hijack-dns';
      } else if (clean.outbound && blockOutTags.has(clean.outbound)) {
        delete clean.outbound;
        clean.action = 'reject';
      } else if (clean.outbound && !validOutboundTags.has(clean.outbound)) {
        clean.outbound = directTag;
      }

      if (clean.fake_ip === true) {
        delete clean.fake_ip;
        clean.ip_cidr = [inet4Range, inet6Range];
      }

      routeRules.push(...expandClashModes(clean));
    }

    cfg.route.rules = routeRules;
    if (!cfg.route.final || !validOutboundTags.has(cfg.route.final)) {
      cfg.route.final = directTag;
    }
  }

  // --- 6. Experimental ---
  if (cfg.experimental && typeof cfg.experimental === 'object') {
    if (cfg.experimental.cache_file && fakeipEnabled) {
      cfg.experimental.cache_file.store_fakeip = true;
    }
  }

  delete cfg.packages_list;
  delete cfg.rule_providers;

  return cfg;
}
