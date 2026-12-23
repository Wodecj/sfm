import crypto from 'node:crypto';
import vm from 'node:vm';
import { compileToSingBox114 } from './singbox114-compiler.mjs';

export const EXPECTED_BUNDLE_SHA256 =
  'af5c3fe1fd521f276b3a749e9426a6ac9a75c407ab11530c4e3ca8eda4b378f0';
export const EXPECTED_HANDLE_SHA256 =
  'a80332fb230728f576a832fc39b0ff50478f25f634c29a9d64737cce96643c12';

function sha256(str) {
  return crypto.createHash('sha256').update(str, 'utf8').digest('hex');
}

function replaceExact(src, target, replacement, label, expectedCount = 1) {
  const parts = src.split(target);
  const count = parts.length - 1;
  if (count !== expectedCount) {
    throw new Error(
      `[patch-bundle] Patch "${label}" expected ${expectedCount} match(es), found ${count}`
    );
  }
  return parts.join(replacement);
}

/**
 * Deterministically patches the upstream sfm/bundle (P1):
 * - Strips 1.16 MiB inline sourcemap (no sourcesContent)
 * - Fixes real TCP bindHost binding, tightens CORS, removes chmod 7777, exposes defaultPassword flag
 * - Fixes TUN apMode watcher & rt_tables lookup, /dev/net/tun symlink, DNS delete crash,
 *   FakeIP inet6_range crash, OutputSingBoxConfig ip_rules/fakeip bugs, Geo Vf n.length bug,
 *   TProxy Jf/Qf infinite recursion, startup g2 backoff, and negative/NaN :id bounds
 * - Replaces high-battery 1s ps, 500ms ip address, 100ms watchdog, and 1s blocking AppLabelCache loops
 * - Syncs built-in default template rule_sets to active MetaCubeX SRS v2 URLs & non-free-data default
 * - Adds authenticated /api/maho/background CRUD endpoints for cross-client background persistence
 */
export function patchBundle(rawBundle, { version }) {
  const actualSha = sha256(rawBundle);
  if (actualSha !== EXPECTED_BUNDLE_SHA256) {
    throw new Error(
      `[patch-bundle] Upstream sfm/bundle SHA-256 mismatch!\n  Expected: ${EXPECTED_BUNDLE_SHA256}\n  Actual:   ${actualSha}`
    );
  }

  // 1. Strip 1.16 MiB inline sourcemap without sourcesContent
  const smIdx = rawBundle.indexOf('//# sourceMappingURL=');
  if (smIdx === -1) {
    throw new Error('[patch-bundle] Missing inline sourceMappingURL marker');
  }
  let code = rawBundle.slice(0, smIdx).trimEnd() + '\n';

  // 2. Security: Harden CheckBindHost (K1) against missing/malformed Host headers
  code = replaceExact(
    code,
    'var K1=()=>async(e,t)=>{let r=$.bindHost,n=new URL(`http://${e.request.header.host}`).hostname;if(["0.0.0.0","::"].includes(r)||["127.0.0.1","localhost","::1"].includes(n)||n===r)return t();e.req.socket.destroy()};',
    'var K1=()=>async(e,t)=>{let r=$.bindHost||"127.0.0.1",n="";try{if(!e.request.header.host){e.req.socket.destroy();return}n=new URL(`http://${e.request.header.host}`).hostname.replace(/^\\[|\\]$/g,"")}catch{e.req.socket.destroy();return}if(["0.0.0.0","::"].includes(r)||["127.0.0.1","localhost","::1"].includes(n)||n===r)return t();e.req.socket.destroy()};',
    'CheckBindHost safe Host parsing'
  );

  // 3. Security: Real bindHost TCP listen + strict CORS origin check + 16mb JSON body limit for background sync
  code = replaceExact(
    code,
    'let t=new bg,r=Buffer.from("MjMzMzM=","base64").toString("utf8");t.use(K1()).use((0,a2.default)()).use((0,o2.koaBody)()).use((0,l2.historyApiFallback)({index:"index.html",whiteList:["/api","/ui"]})).use((0,c2.default)((0,s2.resolve)(xe,"./src/maho"))).use(Y1()).use(A_()),t.listen(parseInt(r),e)',
    'let t=new bg,r=process.env.SFM_PORT||Buffer.from("MjMzMzM=","base64").toString("utf8"),sfmBindHost=$.bindHost||"127.0.0.1";t.use(K1()).use((0,a2.default)({origin(ctx){let o=ctx.get("Origin");if(!o)return"";try{let u=new URL(o);if(u.protocol!=="http:"&&u.protocol!=="https:")return"";let h=u.hostname.replace(/^\\[|\\]$/g,""),bh=$.bindHost||"127.0.0.1";if(["127.0.0.1","localhost","::1"].includes(h)||h===bh)return o;if(["0.0.0.0","::"].includes(bh)&&ctx.request.header.host){let rh=new URL(`http://${ctx.request.header.host}`).hostname.replace(/^\\[|\\]$/g,"");if(h===rh)return o}}catch{}return""}})).use((0,o2.koaBody)({jsonLimit:"16mb",textLimit:"16mb"})).use((0,l2.historyApiFallback)({index:"index.html",whiteList:["/api","/ui"]})).use((0,c2.default)((0,s2.resolve)(xe,"./src/maho"))).use(Y1()).use(A_()),t.listen(parseInt(r,10),sfmBindHost,e)',
    'real bindHost listen and strict CORS'
  );

  // 4. Security: Remove chmod 7777 on singBox -> chmod 0755
  code = replaceExact(
    code,
    'K(`chmod 7777 "${Dt}"`),K(`chown 0:0 "${Dt}"`)',
    'K(`chmod 0755 "${Dt}"`),K(`chown 0:0 "${Dt}"`)',
    'remove chmod 7777 in SingBoxController'
  );

  // 5. Security & Version: Expose current version + defaultPassword flag on GET /api/maho
  code = replaceExact(
    code,
    'e.body={platform:ve,...$,version:"202408160739"},e.status=200',
    `e.body={platform:ve,...$,version:${JSON.stringify(version)},defaultPassword:$.authorizationKey==="node"},e.status=200`,
    'update /api/maho version and defaultPassword indicator'
  );

  // 6. Bug Fix: /dev/net/tun inverted symlink logic
  code = replaceExact(
    code,
    '(0,Wt.existsSync)("/dev/tun")||K("ln -s /dev/tun /dev/net/tun")',
    '(0,Wt.existsSync)("/dev/net/tun")||((0,Wt.existsSync)("/dev/tun")&&K("ln -s /dev/tun /dev/net/tun"))',
    'fix /dev/net/tun symlink condition'
  );

  // 7. Bug Fix: TUN apMode watcher (path.resolve arg order reversed, missing _4(ie.device), initial lookup -1)
  code = replaceExact(
    code,
    'k4=async()=>{for(let e of(0,Wt.readdirSync)("/data/misc/net")){let t=new AbortController,{signal:r}=t;il.push(t),new Promise(async(n,i)=>{try{let a=(0,nm.watch)((0,Do.resolve)(e,"/data/misc/net"),{signal:r});for await(let o of a){await No(1e3);let s=await _4();s===-1||ie.index===s||(await im(),ie.index=s,await am())}}catch(a){a.name==="AbortError"&&n(),i(a)}})}},E4=async()=>{for(let e of il)e.abort();il.length=0},ll=async(e,t=!1)=>{t===!0&&await No(2e3),ie.enabled=!0,ie.mode="tun",ie.device=e,ie.ipv6=$.ipv6,$.apMode.compatibilityMode===!0&&await sl(),await am(),await k4(),B("APMode \\u5DF2\\u5F00\\u542F")}',
    'k4=async()=>{if(!(0,Wt.existsSync)("/data/misc/net/rt_tables"))return;let t=new AbortController,{signal:r}=t;il.push(t);(async()=>{try{let a=(0,nm.watch)("/data/misc/net/rt_tables",{signal:r});for await(let o of a){await No(1e3);let s=await _4(ie.device);s===-1||ie.index===s||(ie.index!==-1&&await im(),ie.index=s,await am())}}catch(a){if(a&&a.name!=="AbortError")te(`APMode \\u76D1\\u542C\\u5F02\\u5E38\\uFF1A${a}`)}})()},E4=async()=>{for(let e of il)e.abort();il.length=0},ll=async(e,t=!1)=>{t===!0&&await No(2e3),ie.enabled=!0,ie.mode="tun",ie.device=e,ie.ipv6=$.ipv6,ie.index=await _4(e),$.apMode.compatibilityMode===!0&&await sl(),ie.index!==-1&&await am(),await k4(),B("APMode \\u5DF2\\u5F00\\u542F")}',
    'fix TUN apMode rt_tables watcher and initial index lookup'
  );

  // 8. Bug Fix: DnsServerDetail delete crash (n.fallback_rules -> r.fallback_rules)
  code = replaceExact(
    code,
    'for(let n of n.fallback_rules)n.server===e&&(n.server=t)',
    'for(let n of r.fallback_rules)n.server===e&&(n.server=t)',
    'fix DnsServerDetail fallback_rules ReferenceError'
  );

  // 9. Bug Fix: DnsFakeIP clear inet6_range crash (tempObj -> e)
  code = replaceExact(
    code,
    'if(r===""){delete tempObj[t];break}',
    'if(r===""){delete e[t];break}',
    'fix DnsFakeIP tempObj ReferenceError'
  );

  // 10. Bug Fix: OutputSingBoxConfig fakeip filter & ip_rules overwrite
  code = replaceExact(
    code,
    't.address=t.address.filter(({address:r})=>r!=="fakeip")',
    't.address=t.address.filter(r=>r!=="fakeip")',
    'fix OutputSingBoxConfig fakeip array filter'
  );
  code = replaceExact(
    code,
    'Array.isArray(h.route.ip_rules)?h.route.rules=h.route.ip_rules.filter(',
    'Array.isArray(h.route.ip_rules)?h.route.ip_rules=h.route.ip_rules.filter(',
    'fix OutputSingBoxConfig ip_rules overwriting rules'
  );

  // 11. Bug Fix: Controller Geo update Vf (n>0 -> n.length>0) and Mf unlinkSync guard
  code = replaceExact(
    code,
    '(0,Xr.unlinkSync)(t),(0,Xr.renameSync)(`${t}.new`,t)',
    '(0,Xr.existsSync)(t)&&(0,Xr.unlinkSync)(t),(0,Xr.renameSync)(`${t}.new`,t)',
    'guard Mf unlinkSync before rename'
  );
  code = replaceExact(
    code,
    'n>0&&await Promise.all(n)',
    'n.length>0&&await Promise.all(n)',
    'fix Vf Promise.all array length check'
  );

  // 12. Bug Fix: :id parameter bounds validation (reject NaN and negative indices)
  code = replaceExact(
    code,
    'var gw=async e=>{try{let{id:t}=e.params,r=parseInt(`${t}`);if(r>z.length-1)throw"ID \\u4E0D\\u5408\\u6CD5";',
    'var gw=async e=>{try{let{id:t}=e.params,r=parseInt(`${t}`,10);if(!Number.isInteger(r)||r<0||r>z.length-1)throw"ID \\u4E0D\\u5408\\u6CD5";',
    'bounds check gw'
  );
  code = replaceExact(
    code,
    'var Ew=async e=>{try{let{id:t}=e.params,r=parseInt(`${t}`);if(r===void 0)throw"\\u7F3A\\u5C11 ID";if(r>z.length-1)throw"ID \\u4E0D\\u5408\\u6CD5";',
    'var Ew=async e=>{try{let{id:t}=e.params,r=parseInt(`${t}`,10);if(!Number.isInteger(r)||r<0||r>z.length-1)throw"ID \\u4E0D\\u5408\\u6CD5";',
    'bounds check Ew'
  );
  code = replaceExact(
    code,
    'u_=async e=>{try{let{id:t}=e.params;if(t===void 0)throw"\\u7F3A\\u5C11 ID";let r=parseInt(`${t}`);if(r>g.dns.servers.length-1)throw"ID \\u4E0D\\u5408\\u6CD5";let n=g.dns.servers[r].tag;g.dns.servers.splice(r,1),e.body="\\u5220\\u9664\\u6210\\u529F \\u55B5",e.status=200,l_(n),ye().catch(i=>errPrint(i))}',
    'u_=async e=>{try{let{id:t}=e.params;if(t===void 0)throw"\\u7F3A\\u5C11 ID";let r=parseInt(`${t}`,10);if(!Number.isInteger(r)||r<0||r>g.dns.servers.length-1)throw"ID \\u4E0D\\u5408\\u6CD5";let n=g.dns.servers[r].tag;g.dns.servers.splice(r,1),e.body="\\u5220\\u9664\\u6210\\u529F \\u55B5",e.status=200,l_(n),ye().catch(i=>H(i))}',
    'bounds check u_ and fix undefined errPrint'
  );
  code = replaceExact(
    code,
    'ww=async e=>{try{let{id:t}=e.params;if(t===void 0)throw"\\u7F3A\\u5C11 ID";if(t>=z.length)throw"ID \\u4E0D\\u5408\\u6CD5";let{name:r,type:n}=z[t];',
    'ww=async e=>{try{let{id:t}=e.params;if(t===void 0)throw"\\u7F3A\\u5C11 ID";let idx=parseInt(`${t}`,10);if(!Number.isInteger(idx)||idx<0||idx>=z.length)throw"ID \\u4E0D\\u5408\\u6CD5";let{name:r,type:n}=z[idx];',
    'bounds check ww'
  );
  code = replaceExact(
    code,
    '_w=async e=>{try{let{id:t}=e.params,{context:r}=e.request.body;if(t===void 0)throw"\\u7F3A\\u5C11 ID";if(r===void 0)throw"\\u7F3A\\u5C11 context";if(t>=z.length)throw"ID \\u4E0D\\u5408\\u6CD5";let{name:n,type:i}=z[t];',
    '_w=async e=>{try{let{id:t}=e.params,{context:r}=e.request.body;if(t===void 0)throw"\\u7F3A\\u5C11 ID";if(r===void 0)throw"\\u7F3A\\u5C11 context";let idx=parseInt(`${t}`,10);if(!Number.isInteger(idx)||idx<0||idx>=z.length)throw"ID \\u4E0D\\u5408\\u6CD5";let{name:n,type:i}=z[idx];',
    'bounds check _w'
  );

  // 13. Battery & Reliability: Replace 100ms busy watchdog interval with event-driven close hook
  code = replaceExact(
    code,
    'Ia=!1,i4=()=>{let e=r=>{te("\\u68C0\\u6D4B\\u5230\\u6838\\u5FC3\\u5173\\u95ED\\uFF0C\\u73B0\\u5F00\\u59CB\\u5C1D\\u8BD5\\u91CD\\u542F\\u6838\\u5FC3");let n=a=>new Promise((o,s)=>{B(`\\u8FDB\\u884C\\u7B2C ${a+1} \\u6B21\\u91CD\\u542F`),Po(),setTimeout(()=>{we?(B("\\u5B88\\u62A4\\u6210\\u529F"),t(),o()):s(n)},3e3)}),i=n(0);for(let a=1;a<r;a++)i=i.then(()=>{},o=>o(a));return i.catch(()=>{Ia=!1,H("\\u5B88\\u62A4\\u5931\\u8D25\\u55B5\\uFF0C\\u8BF7\\u67E5\\u770B\\u65E5\\u5FD7\\u5E76\\u68C0\\u67E5\\u60A8\\u7684\\u914D\\u7F6E")})},t=()=>{let r=setInterval(()=>{Ia?we||(clearInterval(r),e(3)):clearInterval(r)},100)};t()}',
    'Ia=!1,sfmGuardBusy=!1,i4=()=>{if(!Ia||we||sfmGuardBusy)return;sfmGuardBusy=!0;(async()=>{te("\\u68C0\\u6D4B\\u5230\\u6838\\u5FC3\\u5173\\u95ED\\uFF0C\\u73B0\\u5F00\\u59CB\\u5C1D\\u8BD5\\u91CD\\u542F\\u6838\\u5FC3");for(let a=0;a<3;a++){if(!Ia)break;B(`\\u8FDB\\u884C\\u7B2C ${a+1} \\u6B21\\u91CD\\u542F`);await Po();await new Promise(o=>setTimeout(o,3e3));if(we){B("\\u5B88\\u62A4\\u6210\\u529F");sfmGuardBusy=!1;return}}Ia=!1,sfmGuardBusy=!1,H("\\u5B88\\u62A4\\u5931\\u8D25\\u55B5\\uFF0C\\u8BF7\\u67E5\\u770B\\u65E5\\u5FD7\\u5E76\\u68C0\\u67E5\\u60A8\\u7684\\u914D\\u7F6E")})()}',
    'replace 100ms watchdog polling with event-driven guard'
  );
  code = replaceExact(
    code,
    'e.on("close",async()=>{await rm(),B("\\u6838\\u5FC3\\u5173\\u95ED")})',
    'e.on("close",async()=>{await rm(),B("\\u6838\\u5FC3\\u5173\\u95ED"),Ia&&de===0&&i4()})',
    'trigger watchdog from singBox close event'
  );

  // 14. Battery & Reliability: Replace 1s execSync(ps) with zero-fork /proc/<pid>/stat every 3s
  code = replaceExact(
    code,
    'al=!1,A4=async e=>{if(!["linux","android"].includes(ve))return;let t="ps";ve==="android"&&(t="/data/data/com.termux/files/usr/bin/ps"),al=!0;let r=async()=>{if(!al)return;let n=R(`${t} h -p ${e} -o %cpu`);return n!==""&&(ol.cpu=n.replaceAll(`\n`,"").replaceAll(/ +/g," ").split(" ")[0]),No(1e3).then(r).catch(()=>{})};r().catch(()=>{})}',
    'al=!1,A4=async e=>{if(!["linux","android"].includes(ve))return;al=!0;let prevTicks=null,prevTs=0;let readTicks=async()=>{try{let s=await nm.readFile(`/proc/${e}/stat`,"utf8"),idx=s.lastIndexOf(")");if(idx===-1)return null;let f=s.slice(idx+2).trim().split(/\\s+/);return Number(f[11]||0)+Number(f[12]||0)}catch{return null}};let r=async()=>{if(!al)return;let now=Date.now(),ticks=await readTicks();if(ticks!==null){if(prevTicks!==null&&now>prevTs){let dt=(now-prevTs)/1e3;let pct=Math.max(0,((ticks-prevTicks)/100/dt)*100);ol.cpu=pct.toFixed(1)}prevTicks=ticks,prevTs=now}if(al)setTimeout(()=>{r().catch(()=>{})},3e3)};r().catch(()=>{})}',
    'replace 1s ps execSync with zero-fork /proc stat reader'
  );

  // 15. Battery & Bug Fix: Replace 500ms execSync(ip address) with zero-fork os.networkInterfaces() (2s) + fix Jf & Qf retry cap
  code = replaceExact(
    code,
    'Jf=async()=>{if(el)return Lt(100,intervalFunc)},An=async e=>{if(await Jf(),tl(),fe.timestamp>0){fe.timestamp=Date.now()+3e3;return}return el=!0,Jr(4),ue.ipv6&&Jr(6),fe.timestamp=Date.now()+3e3,new Promise((t,r)=>{let n=()=>{fe.timestamp===-1&&r(),Date.now()>=fe.timestamp&&(fe.timestamp=0,t()),Lt(100,n)};n()}).then(()=>(tl(),Qf(e))).finally(()=>{el=!1})},Qf=async e=>{try{Ro(4,[...$o.v4,...fe.v4],e),ue.ipv6&&Ro(6,[...$o.v6,...fe.v6],e)}catch{return Jr(4),ue.ipv6&&Jr(6),Qf(e)}},em=()=>{fe.watching||(fe.watching=!0,intervalFunc=()=>{if(fe.watching){if(fe.filling){Lt(500,intervalFunc);return}{let e=new Set(fe.v4),t=K("ip address | grep -w inet | grep -v 127 | awk \'{print $2}\'");if(t!==""){let r=new Set(t.split(`\n`).map(n=>n.trim()).filter(n=>n!==""));if(e.size!==r.size){An().then(()=>Lt(500,intervalFunc));return}for(let n of e)if(!r.has(n)){An().then(()=>Lt(500,intervalFunc));return}for(let n of r)if(!e.has(n)){An().then(()=>Lt(500,intervalFunc));return}}}if(ue.ipv6){let e=new Set(fe.v6),t=K("ip address | grep -w inet6 | grep -v ::1 | grep -v fe80 | awk \'{print $2}\'");if(t!==""){let r=new Set(t.split(`\n`).map(n=>n.trim()).filter(n=>n!==""));if(e.size!==r.size){An().then(()=>Lt(500,intervalFunc));return}for(let n of e)if(!r.has(n)){An().then(()=>Lt(500,intervalFunc));return}for(let n of r)if(!e.has(n)){An().then(()=>Lt(500,intervalFunc));return}}}Lt(500,intervalFunc)}},intervalFunc())},rl=()=>{fe.watching=!1,fe.timestamp=-1,fe.filling=!1},nl=e=>{rl(),An(e).then(em)},tm=async()=>{await Jf(),m4()},Lt=(e=0,t=()=>{})=>new Promise((r,n)=>{setTimeout(()=>{try{let i=t();r(i)}catch(i){n(i)}},e)}),tl=()=>{fe.filling=!0,fe.v4.length=0,fe.v6.length=0;{let e=new Set(R("ip address | grep -w inet | grep -v 127 | awk \'{print $2}\'").split(`\n`).map(t=>t.trim()).filter(t=>t!==""));for(let t of e)fe.v4.push(t)}if(ue.ipv6){let e=new Set(R("ip address | grep -w inet6 | grep -v ::1 | grep -v fe80 | awk \'{print $2}\'").split(`\n`).map(t=>t.trim()).filter(t=>t!==""));for(let t of e)fe.v6.push(t)}fe.filling=!1};',
    'sfmOs=require("os"),sfmNetAddrs=()=>{let v4=new Set,v6=new Set,ifs=sfmOs.networkInterfaces();for(let k of Object.keys(ifs)){for(let a of ifs[k]||[]){if(!a||a.internal||!a.cidr)continue;if(a.family==="IPv4"||a.family===4){if(!a.address.startsWith("127."))v4.add(a.cidr)}else if(a.family==="IPv6"||a.family===6){if(a.address!=="::1"&&!a.address.toLowerCase().startsWith("fe80"))v6.add(a.cidr)}}}return{v4,v6}},Jf=async()=>{while(el)await Lt(100)},An=async e=>{if(await Jf(),tl(),fe.timestamp>0){fe.timestamp=Date.now()+3e3;return}return el=!0,Jr(4),ue.ipv6&&Jr(6),fe.timestamp=Date.now()+3e3,new Promise((t,r)=>{let n=()=>{if(fe.timestamp===-1)return r();if(Date.now()>=fe.timestamp){fe.timestamp=0;return t()}Lt(100,n)};n()}).then(()=>(tl(),Qf(e,0))).finally(()=>{el=!1})},Qf=async(e,retry=0)=>{try{Ro(4,[...$o.v4,...fe.v4],e),ue.ipv6&&Ro(6,[...$o.v6,...fe.v6],e)}catch(err){if(retry>=3)throw err;Jr(4),ue.ipv6&&Jr(6);await Lt(500);return Qf(e,retry+1)}},em=()=>{if(fe.watching)return;fe.watching=!0;let tick=()=>{if(!fe.watching)return;if(fe.filling){Lt(2e3,tick);return}let{v4,v6}=sfmNetAddrs();let changed=v4.size!==fe.v4.length||fe.v4.some(x=>!v4.has(x));if(!changed&&ue.ipv6)changed=v6.size!==fe.v6.length||fe.v6.some(x=>!v6.has(x));if(changed){An().catch(err=>H(err)).finally(()=>fe.watching&&Lt(2e3,tick));return}Lt(2e3,tick)};tick()},rl=()=>{fe.watching=!1,fe.timestamp=-1,fe.filling=!1},nl=e=>{rl(),An(e).then(em).catch(err=>H(err))},tm=async()=>{await Jf(),m4()},Lt=(e=0,t=()=>{})=>new Promise((r,n)=>{setTimeout(()=>{try{let i=t();r(i)}catch(i){n(i)}},e)}),tl=()=>{fe.filling=!0,fe.v4.length=0,fe.v6.length=0;let{v4,v6}=sfmNetAddrs();for(let t of v4)fe.v4.push(t);if(ue.ipv6)for(let t of v6)fe.v6.push(t);fe.filling=!1};',
    'replace 500ms ip address execSync with zero-fork os.networkInterfaces'
  );

  // 16. Battery & Stability: Async AppLabelCache with 15s interval, quoted args, and try/catch guards
  code = replaceExact(
    code,
    'var gP="/data/data/com.termux/files/usr/bin",Zt={},xc=0,yP=e=>{for(let t of e){let r=R(`${gP}/aapt dump badging ${t} | grep application-label`);if(r==="")continue;let n=r.split(`\n`),i={};for(let a of n){let[o,s]=a.split(":");i[o.trim()]=s.trim().slice(1,-1)}return i["application-label-zh-CN"]!==void 0?i["application-label-zh-CN"]:i["application-label-zh"]!==void 0?i["application-label-zh"]:i["application-label"]}return""},bP=e=>{let t=R(`dumpsys package ${e} | grep \'path:\'`).split(`\n`).map(a=>a.trim()),r=new Set([]);for(let a of t)r.add(a.slice(5).trim());let n=R(`dumpsys package ${e} | grep \'resourcePath=\'`).trim();if(n!=="")for(let a of n.split(`\n`)){let o=a.trim().slice(13);if((0,Te.lstatSync)(o).isDirectory())for(let s of(0,Te.readdirSync)(o).filter(c=>c.endsWith(".apk")))r.add(`${o}/${s}`);else if(o.endsWith(".apk"))r.add(o);else{o=(0,d_.dirname)(o);for(let s of(0,Te.readdirSync)(o).filter(c=>c.endsWith(".apk")))r.add(`${o}/${s}`)}}let i=[];for(let a of r)i.push(a);return i},xP=e=>{e==="android"?Zt.android="\\u7CFB\\u7EDF\\u6846\\u67B6":Zt[e]=yP(bP(e))},wP=()=>{let e=(0,Te.readFileSync)("/data/system/packages.list",{encoding:"utf8"}).trim().split(`\n`).map(t=>t.split(" ")[0]);for(let t of Object.keys(Zt).filter(r=>e.indexOf(r)===-1))delete Zt[t];for(let t of e.filter(r=>Object.keys(Zt).indexOf(r)===-1))xP(t)},f_=()=>{let{mtimeMs:e}=(0,Te.statSync)("/data/system/packages.list"),t=Math.floor(e);t!==xc&&(wP(),xc=t,(0,Te.writeFileSync)(`${wr}.new`,JSON.stringify({updateTime:xc,labels:Zt},null,2),{flag:"w",encoding:"utf8"}),(0,Te.renameSync)(`${wr}.new`,wr)),setTimeout(f_,1e3)}',
    'var gP="/data/data/com.termux/files/usr/bin",Zt={},xc=0,sfmQ=s=>"\'"+String(s).replace(/\'/g,"\'\\\\\'\'")+"\'",sfmExecAsync=cmd=>new Promise(res=>{vi.exec(cmd,{...To,maxBuffer:2*1024*1024},(err,out)=>res(err?"":String(out||"").trim()))}),yP=async e=>{for(let t of e){if(!t)continue;let r=await sfmExecAsync(`${gP}/aapt dump badging ${sfmQ(t)} | grep application-label`);if(r==="")continue;let n=r.split(`\n`),i={};for(let a of n){let idx=a.indexOf(":");if(idx===-1)continue;i[a.slice(0,idx).trim()]=a.slice(idx+1).trim().slice(1,-1)}return i["application-label-zh-CN"]!==void 0?i["application-label-zh-CN"]:i["application-label-zh"]!==void 0?i["application-label-zh"]:i["application-label"]||""}return""},bP=async e=>{let out=await sfmExecAsync(`dumpsys package ${sfmQ(e)} | grep -E "path:|resourcePath="`),r=new Set;for(let line of out.split(`\n`)){let l=line.trim();if(l.startsWith("path:")){let p=l.slice(5).trim();if(p)r.add(p)}else if(l.startsWith("resourcePath=")){let o=l.slice(13).trim();if(!o)continue;try{if((0,Te.lstatSync)(o).isDirectory()){for(let s of(0,Te.readdirSync)(o).filter(c=>c.endsWith(".apk")))r.add(`${o}/${s}`)}else if(o.endsWith(".apk")){r.add(o)}else{let d=(0,d_.dirname)(o);for(let s of(0,Te.readdirSync)(d).filter(c=>c.endsWith(".apk")))r.add(`${d}/${s}`)}}catch{}}}return[...r]},xP=async e=>{if(e==="android"){Zt.android="\\u7CFB\\u7EDF\\u6846\\u67B6";return}Zt[e]=await yP(await bP(e))},wP=async()=>{let e=(0,Te.readFileSync)("/data/system/packages.list",{encoding:"utf8"}).trim().split(`\n`).map(t=>t.split(" ")[0]).filter(Boolean);let set=new Set(e);for(let t of Object.keys(Zt))if(!set.has(t))delete Zt[t];for(let t of e)if(!(t in Zt))await xP(t)},f_=async()=>{try{let{mtimeMs:e}=(0,Te.statSync)("/data/system/packages.list"),t=Math.floor(e);if(t!==xc){await wP();xc=t;(0,Te.writeFileSync)(`${wr}.new`,JSON.stringify({updateTime:xc,labels:Zt},null,2),{flag:"w",encoding:"utf8"});(0,Te.renameSync)(`${wr}.new`,wr)}}catch{}setTimeout(()=>{f_().catch(()=>{})},15e3)}',
    'async non-blocking AppLabelCache with 15s poll and shell quoting'
  );

  // 17. Startup backoff on fatal error instead of tight 100% CPU loop
  code = replaceExact(
    code,
    'g2=()=>C$().catch(e=>(console.log(e),g2()));g2();',
    'g2=(n=0)=>C$().catch(e=>{console.log(e);let d=Math.min(3e4,1e3*Math.pow(2,Math.min(n,5)));setTimeout(()=>g2(n+1),d)});g2();',
    'add exponential backoff to startup retry loop'
  );

  // 18. Sync built-in default template rule_sets & default_mode & outbound-unknown detour inside bundle
  code = replaceExact(
    code,
    '{tag:"outbound-unknown",address:["https://dns.pub/dns-query","https://dns.alidns.com/dns-query"],detour:"\\u5927\\u5382\\u7F8A\\u6BDB"}',
    '{tag:"outbound-unknown",address:["https://dns.pub/dns-query","https://dns.alidns.com/dns-query"],detour:"\\u672C\\u673A\\u76F4\\u8FDE"}',
    'default template outbound-unknown detour'
  );
  code = replaceExact(
    code,
    'default_mode:"\\u89C4\\u5219\\u6A21\\u5F0F-\\u6211\\u8981\\u514D\\u6D41-FakeIP"',
    'default_mode:"\\u89C4\\u5219\\u6A21\\u5F0F-\\u6211\\u4E0D\\u514D\\u6D41-FakeIP"',
    'default template non-free-data default_mode'
  );
  code = replaceExact(
    code,
    'rule_set:[{tag:"\\u5E7F\\u544A\\u62E6\\u622A",path:"./RuleProviders/\\u5E7F\\u544A\\u62E6\\u622A.srs",url:"https://raw.githubusercontent.com/Yuu518/sing-box-rules/rule_set/rule_set_site/category-ads-all.srs",...Nt},{tag:"\\u6D77\\u5916\\u516C\\u53F8-\\u57DF\\u540D",path:"./RuleProviders/\\u6D77\\u5916\\u516C\\u53F8-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-geolocation-!cn.srs",...Nt},{tag:"\\u6D77\\u5916\\u516C\\u53F8-\\u5927\\u9646\\u670D\\u52A1-\\u57DF\\u540D",path:"./RuleProviders/\\u6D77\\u5916\\u516C\\u53F8-\\u5927\\u9646\\u670D\\u52A1-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-geolocation-!cn@cn.srs",...Nt},{tag:"\\u5927\\u9646\\u76F8\\u5173-\\u57DF\\u540D",path:"./RuleProviders/\\u5927\\u9646\\u76F8\\u5173-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-cn.srs",...Nt},{tag:"\\u5927\\u9646\\u76F8\\u5173-\\u6D77\\u5916\\u670D\\u52A1-\\u57DF\\u540D",path:"./RuleProviders/\\u5927\\u9646\\u76F8\\u5173-\\u6D77\\u5916\\u670D\\u52A1-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-cn@!cn.srs",...Nt},{tag:"\\u5927\\u9646\\u76F8\\u5173-IP",path:"./RuleProviders/\\u5927\\u9646\\u76F8\\u5173-IP.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geoip/cn.srs",...Nt},{tag:"tiktok-\\u57DF\\u540D",path:"./RuleProviders/tiktok-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-tiktok@!cn.srs",...Nt},{tag:"\\u5B57\\u8282\\u8DF3\\u52A8-\\u57DF\\u540D",path:"./RuleProviders/\\u5B57\\u8282\\u8DF3\\u52A8-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-bytedance.srs",...Nt},{tag:"\\u82F9\\u679C-\\u57DF\\u540D",path:"./RuleProviders/\\u82F9\\u679C-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-apple.srs",...Nt},{tag:"\\u864E\\u7259-\\u57DF\\u540D",path:"./RuleProviders/\\u864E\\u7259-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-huya.srs",...Nt},{tag:"\\u6597\\u9C7C-\\u57DF\\u540D",path:"./RuleProviders/\\u6597\\u9C7C-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-douyu.srs",...Nt}',
    'rule_set:[{tag:"\\u5E7F\\u544A\\u62E6\\u622A",path:"./RuleProviders/\\u5E7F\\u544A\\u62E6\\u622A.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/category-ads-all.srs",...Nt},{tag:"\\u6D77\\u5916\\u516C\\u53F8-\\u57DF\\u540D",path:"./RuleProviders/\\u6D77\\u5916\\u516C\\u53F8-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/geolocation-!cn.srs",...Nt},{tag:"\\u6D77\\u5916\\u516C\\u53F8-\\u5927\\u9646\\u670D\\u52A1-\\u57DF\\u540D",path:"./RuleProviders/\\u6D77\\u5916\\u516C\\u53F8-\\u5927\\u9646\\u670D\\u52A1-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/category-companies@cn.srs",...Nt},{tag:"\\u5927\\u9646\\u76F8\\u5173-\\u57DF\\u540D",path:"./RuleProviders/\\u5927\\u9646\\u76F8\\u5173-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/cn.srs",...Nt},{tag:"\\u5927\\u9646\\u76F8\\u5173-\\u6D77\\u5916\\u670D\\u52A1-\\u57DF\\u540D",path:"./RuleProviders/\\u5927\\u9646\\u76F8\\u5173-\\u6D77\\u5916\\u670D\\u52A1-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/category-companies@!cn.srs",...Nt},{tag:"\\u5927\\u9646\\u76F8\\u5173-IP",path:"./RuleProviders/\\u5927\\u9646\\u76F8\\u5173-IP.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geoip/cn.srs",...Nt},{tag:"tiktok-\\u57DF\\u540D",path:"./RuleProviders/tiktok-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/tiktok@!cn.srs",...Nt},{tag:"\\u5B57\\u8282\\u8DF3\\u52A8-\\u57DF\\u540D",path:"./RuleProviders/\\u5B57\\u8282\\u8DF3\\u52A8-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/bytedance.srs",...Nt},{tag:"\\u82F9\\u679C-\\u57DF\\u540D",path:"./RuleProviders/\\u82F9\\u679C-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/apple.srs",...Nt},{tag:"\\u864E\\u7259-\\u57DF\\u540D",path:"./RuleProviders/\\u864E\\u7259-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/huya.srs",...Nt},{tag:"\\u6597\\u9C7C-\\u57DF\\u540D",path:"./RuleProviders/\\u6597\\u9C7C-\\u57DF\\u540D.srs",url:"https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/douyu.srs",...Nt}',
    'update built-in default template rule_sets to MetaCubeX SRS v2'
  );

  // 19. Feature: Authenticated Background Persistence API (/api/maho/background)
  const bgApiSnippet = `q.put("/box/config",L,p_);
(function(){
  const bgFs=require("fs"),bgPath=require("path"),bgDir=bgPath.resolve(xe,"./src/maho-bg"),metaFile=bgPath.join(bgDir,"meta.json"),imgFile=bgPath.join(bgDir,"image.bin");
  const clamp=(v,l,h)=>Math.min(h,Math.max(l,v));
  const sanitize=(v)=>{
    const d={theme:0,veil:18,glass:68,layoutVersion:2,mode:"fill",x:.5,y:.5,z:1,w:0,h:0,hasImage:!1,mime:"",updatedAt:Date.now()};
    if(!v||typeof v!=="object")return d;
    for(const[k,lo,hi]of[["veil",0,100],["glass",0,100],["x",0,1],["y",0,1],["z",1,4]])if(Number.isFinite(v[k]))d[k]=clamp(v[k],lo,hi);
    if(["fill","fit","stretch"].includes(v.mode))d.mode=v.mode;
    if(Number.isFinite(v.w)&&v.w>0&&v.w<=8192)d.w=Math.round(v.w);
    if(Number.isFinite(v.h)&&v.h>0&&v.h<=8192)d.h=Math.round(v.h);
    if(Number.isInteger(v.theme)&&v.theme>=0&&v.theme<=4)d.theme=v.theme;
    return d;
  };
  q.get("/maho/background",L,async ctx=>{
    if(!bgFs.existsSync(metaFile)){ctx.status=200;ctx.body={empty:!0};return}
    const meta=JSON.parse(bgFs.readFileSync(metaFile,"utf8"));
    let image="";
    if(meta.hasImage&&meta.mime&&bgFs.existsSync(imgFile)){
      image="data:"+meta.mime+";base64,"+bgFs.readFileSync(imgFile).toString("base64");
    }
    ctx.status=200;ctx.body={...meta,image,empty:!1};
  });
  q.put("/maho/background",L,async ctx=>{
    const body=ctx.request.body;
    if(!body||typeof body!=="object"){ctx.status=400;ctx.body="Invalid payload";return}
    const d=sanitize(body);
    bgFs.mkdirSync(bgDir,{recursive:!0});
    if(typeof body.image==="string"&&body.image.length>0){
      const m=/^data:(image\\/(?:webp|jpeg|png));base64,([A-Za-z0-9+/]+=*)$/.exec(body.image);
      if(!m){ctx.status=400;ctx.body="Unsupported image format";return}
      const raw=Buffer.from(m[2],"base64");
      if(!raw.length||raw.length>10*1024*1024){ctx.status=413;ctx.body="Image too large";return}
      bgFs.writeFileSync(imgFile+".tmp",raw);bgFs.renameSync(imgFile+".tmp",imgFile);
      d.hasImage=!0;d.mime=m[1];
    }else if(body.keepImage===!0&&bgFs.existsSync(metaFile)&&bgFs.existsSync(imgFile)){
      const prev=JSON.parse(bgFs.readFileSync(metaFile,"utf8"));
      d.hasImage=Boolean(prev.hasImage);d.mime=prev.mime||"";
      if(!d.w&&prev.w)d.w=prev.w;if(!d.h&&prev.h)d.h=prev.h;
    }else{
      if(bgFs.existsSync(imgFile))bgFs.unlinkSync(imgFile);
      d.hasImage=!1;d.mime="";d.w=0;d.h=0;
      if(d.theme===4)d.theme=0;
    }
    bgFs.writeFileSync(metaFile+".tmp",JSON.stringify(d,null,2),"utf8");
    bgFs.renameSync(metaFile+".tmp",metaFile);
    ctx.status=200;ctx.body={ok:!0,updatedAt:d.updatedAt};
  });
  q.delete("/maho/background",L,async ctx=>{
    if(bgFs.existsSync(metaFile))bgFs.unlinkSync(metaFile);
    if(bgFs.existsSync(imgFile))bgFs.unlinkSync(imgFile);
    ctx.status=204;
  });
})();`;

  code = replaceExact(code, 'q.put("/box/config",L,p_);', bgApiSnippet, 'register /api/maho/background routes');

  // 20. P2-1: Official sing-box 1.14+ support (compile box.json, AnyTLS parsers, reload hook)
  code = replaceExact(
    code,
    'Ao=new Set(["http","socks","shadowsocks","shadowsocksr","vmess","vless","trojan","shadowtls","hysteria","hysteria2","wireguard","tuic","ssh","tor"])',
    'Ao=new Set(["http","socks","shadowsocks","shadowsocksr","vmess","vless","trojan","shadowtls","hysteria","hysteria2","wireguard","tuic","ssh","tor","anytls"])',
    'allow anytls outbound type in Ao'
  );

  // Native URI parser: anytls://password@host:port?sni=...&insecure=1&alpn=h2#name
  const nativeAnytlsHelper = `var sfmParseAnytlsUri=async(e="",t={})=>{let u=new URL(e),host=u.hostname.replace(/^\\[|\\]$/g,""),port=parseInt(u.port||"443",10),pwd=decodeURIComponent(u.username||""),tag=decodeURIComponent((u.hash||"").slice(1))||\`\${host}:\${port}\`,q=u.searchParams,sni=q.get("sni")||q.get("peer")||host,insecure=q.get("insecure")==="1"||q.get("allowInsecure")==="1",alpn=q.get("alpn");let out={tag,type:"anytls",server:host,server_port:port,password:pwd,tls:{enabled:!0,server_name:sni,...(insecure?{insecure:!0}:{}),...(alpn?{alpn:alpn.split(",").filter(Boolean)}:{})}};return out};`;
  code = replaceExact(
    code,
    'case"tuic":{c=tn(Sm,a,e,n,p,r);break}}',
    'case"tuic":{c=tn(Sm,a,e,n,p,r);break}case"anytls":{c=tn(sfmParseAnytlsUri,a,e,n,p,r);break}}',
    'add anytls to NativeParser switch'
  );
  code = replaceExact(
    code,
    'var Tm=async(e={},t={})=>{',
    `${nativeAnytlsHelper}var Tm=async(e={},t={})=>{`,
    'define sfmParseAnytlsUri helper'
  );

  // Clash YAML parser: type: anytls
  const clashAnytlsHelper = `var sfmParseAnytlsClash=async(e={})=>{let alpn=Array.isArray(e.alpn)?e.alpn:typeof e.alpn==="string"?e.alpn.split(",").filter(Boolean):void 0;let out={tag:\`\${e.name}\`,type:"anytls",server:\`\${e.server}\`,server_port:parseInt(\`\${e.port}\`,10),password:\`\${e.password||""}\`,tls:{enabled:!0,server_name:\`\${e.sni||e.servername||e.server}\`,...(e["skip-cert-verify"]?{insecure:!0}:{}),...(alpn&&alpn.length?{alpn}:{})}};if(e["idle-session-check-interval"])out.idle_session_check_interval=\`\${e["idle-session-check-interval"]}s\`.replace(/ss$/,"s");if(e["idle-session-timeout"])out.idle_session_timeout=\`\${e["idle-session-timeout"]}s\`.replace(/ss$/,"s");if(Number.isInteger(e["min-idle-session"]))out.min_idle_session=e["min-idle-session"];return out};`;
  code = replaceExact(
    code,
    'case"wireguard":c=kt(Bm,a,e,n,s,r);break}',
    'case"wireguard":c=kt(Bm,a,e,n,s,r);break;case"anytls":c=kt(sfmParseAnytlsClash,a,e,n,s,r);break}',
    'add anytls to ClashParser switch'
  );
  code = replaceExact(
    code,
    'var gE=[',
    `${clashAnytlsHelper}var gE=[`,
    'define sfmParseAnytlsClash helper'
  );

  // Compile box.json into official sing-box 1.14 schema right inside Bf()
  const compilerFnSrc = `var sfmCompileSingBox114=${compileToSingBox114.toString()};`;
  code = replaceExact(
    code,
    'Bf=async()=>{try{(0,lt.writeFileSync)(mo,JSON.stringify(h,null,2),{flag:"w",encoding:"utf8"})}catch(e){throw`\\u6A21\\u5757\\u5DE5\\u4F5C\\u914D\\u7F6E\\u5199\\u5165\\u5931\\u8D25\\uFF0C\\u9519\\u8BEF\\u4FE1\\u606F\\u662F\\uFF1A${e}`}}',
    `sfmCompile114=${compileToSingBox114.toString()},Bf=async()=>{try{let out=sfmCompile114(h,xe,lt,require("path"));(0,lt.writeFileSync)(mo,JSON.stringify(out,null,2),{flag:"w",encoding:"utf8"})}catch(e){throw\`\\u6A21\\u5757\\u5DE5\\u4F5C\\u914D\\u7F6E\\u5199\\u5165\\u5931\\u8D25\\uFF0C\\u9519\\u8BEF\\u4FE1\\u606F\\u662F\\uFF1A\${e}\`}}`,
    'compile box.json to official sing-box 1.14 schema in Bf()'
  );
  void compilerFnSrc;

  // Replace PuerNya Clash API /providers/proxies reload with debounced official sing-box restart
  code = replaceExact(
    code,
    'bh=e=>{let{port:t,secret:r,tls:n,sni:i}=Yr,a="http",o="127.0.0.1";n&&(a="https",i!==""&&(o=i)),ja.put(`${a}://${o}:${t}/providers/proxies/${encodeURIComponent(e)}`,"",{headers:{Authorization:`Bearer ${r}`}}).catch(()=>{})}',
    'sfmReloadTimer=null,bh=()=>{if(de===0&&we){clearTimeout(sfmReloadTimer);sfmReloadTimer=setTimeout(()=>{de===0&&we&&s4().catch(err=>H(err))},1500)}}',
    'replace PuerNya Clash provider reload with debounced restart for official sing-box 1.14'
  );

  // Verify patched bundle parses with zero JS syntax errors!
  new vm.Script(code, { filename: 'sfm/bundle' });
  return code;
}

/**
 * Strips inline sourcemap from `handle` and fixes shell quoting + lstatSync try/catch.
 */
export function patchHandle(rawHandle) {
  const actualSha = sha256(rawHandle);
  if (actualSha !== EXPECTED_HANDLE_SHA256) {
    throw new Error(
      `[patch-bundle] Upstream handle SHA-256 mismatch!\n  Expected: ${EXPECTED_HANDLE_SHA256}\n  Actual:   ${actualSha}`
    );
  }
  const smIdx = rawHandle.indexOf('//# sourceMappingURL=');
  let code = (smIdx === -1 ? rawHandle : rawHandle.slice(0, smIdx)).trimEnd() + '\n';

  code = replaceExact(
    code,
    'U(`${kt}/aapt dump badging ${$} | grep application-label`)',
    'U(`${kt}/aapt dump badging \'${String($).replace(/\'/g,"\'\\\\\'\'")}\' | grep application-label`)',
    'handle quote aapt path'
  );
  code = replaceExact(
    code,
    'if((0,O.lstatSync)(d).isDirectory())for(let w of(0,O.readdirSync)(d).filter(x=>x.endsWith(".apk")))$.add(`${d}/${w}`);else if(d.endsWith(".apk"))$.add(d);else{d=(0,ct.dirname)(d);for(let w of(0,O.readdirSync)(d).filter(x=>x.endsWith(".apk")))$.add(`${d}/${w}`)}',
    'try{if((0,O.lstatSync)(d).isDirectory())for(let w of(0,O.readdirSync)(d).filter(x=>x.endsWith(".apk")))$.add(`${d}/${w}`);else if(d.endsWith(".apk"))$.add(d);else{d=(0,ct.dirname)(d);for(let w of(0,O.readdirSync)(d).filter(x=>x.endsWith(".apk")))$.add(`${d}/${w}`)}}catch{}',
    'handle guard lstatSync/readdirSync'
  );

  new vm.Script(code, { filename: 'handle' });
  return code;
}
