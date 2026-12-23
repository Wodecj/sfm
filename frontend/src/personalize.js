const ICON_SVG =
  '<svg viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="10" r="1.6"/><path d="m4 17 4-3 3 2 5-5 5 5"/></svg>'

const THEME_NAMES = ['默认', '海洋', '森林', '晚霞', '自选']
const THEME_COLORS = [
  ['#66a9c9', '#87cdea'],
  ['#075e89', '#96e0ff'],
  ['#105c51', '#92e7cf'],
  ['#963b54', '#ffbdc5'],
  ['#164969', '#cbecff'],
]

const FONT_COLOR_PRESETS = [
  { label: '自动', value: '' },
  { label: '深墨', value: '#162e43' },
  { label: '纯白', value: '#ffffff' },
  { label: '雾银', value: '#e2e8f0' },
  { label: '海蓝', value: '#0369a1' },
  { label: '樱粉', value: '#be185d' },
  { label: '翠绿', value: '#047857' },
  { label: '琥珀', value: '#b45309' },
]

const HEX_COLOR_RE = /^#[0-9a-f]{6}$/i
const FALLBACK_KEY = 'sfm.local.background.v1'
const clamp = (v, l = 0, h = 1) => Math.min(h, Math.max(l, v))

function sceneSvg(k) {
  const [top, mid, low, far, near, base, sun] = [
    [],
    ['#1755ac', '#50bbe1', '#c4f3e9', '#459cc9', '#127daa', '#104784', '#fbffdc'],
    ['#246765', '#9ecfad', '#f8ecbc', '#78aa88', '#377c6a', '#135455', '#ffffdd'],
    ['#873c80', '#ef8088', '#ffd69d', '#e28179', '#b35064', '#6e375e', '#fff0ba'],
  ][k]
  let art =
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 420 800"><defs><linearGradient id="sky" x2=".25" y2="1"><stop stop-color="${top}"/><stop offset=".48" stop-color="${mid}"/><stop offset=".74" stop-color="${low}"/></linearGradient><radialGradient id="light"><stop stop-color="${sun}" stop-opacity=".72"/><stop offset="1" stop-color="${sun}" stop-opacity="0"/></radialGradient></defs>` +
    `<path fill="url(#sky)" d="M0 0h420v800H0z"/><circle fill="url(#light)" cx="300" cy="376" r="176"/><circle fill="${sun}" cx="300" cy="376" r="${k === 3 ? 62 : 38}"/>`
  const paths =
    k === 1
      ? [
          'M0 449Q110 430 220 447T420 455',
          'M0 508C90 450 203 602 420 473',
          'M0 540C125 670 288 484 420 556',
          'M0 676C172 495 306 760 420 593',
        ]
      : [
          'M0 382L55 405L114 355L180 431L234 384L278 440L367 394L420 448',
          'M0 421L96 470L155 450L254 533L372 442L420 420',
          'M0 540Q70 502 200 557T420 507',
          'M0 573Q142 684 260 622T420 565',
        ]
  paths.forEach((d, i) => {
    const fill = [far, near, base, base][i]
    art += `<path fill="${fill}" opacity="${[0.68, 0.72, 0.72, 1][i]}" d="${d}V800H0Z"/>`
    if (k === 1 && i === 0) {
      for (let j = 0; j < 15; j++) {
        art += `<path stroke="${sun}" opacity=".54" stroke-width="2" stroke-linecap="round" d="M${275 + Math.sin(j * 8) * 18} ${456 + 4 * j}h${35 + 17 * Math.sin(j * 5)}"/>`
      }
    }
  })
  if (k === 2) {
    for (let j = 0; j < 45; j++) {
      const x = j * 10
      const y = 685 - 0.002 * (x - 180) ** 2 + 16 * Math.cos(j)
      const s = 0.4 + Math.abs(x - 200) * 0.003 + 0.4 * Math.sin(j * 27)
      art += `<path fill="${base}" transform="translate(${x} ${y}) scale(${s})" d="M0 -113L-14 -72L-6 -76L-21 -43L-10 -46L-27 0H27L10 -46L21 -43L6 -76L14 -72Z"/>`
    }
  }
  art += '</svg>'
  return 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(art)
}

const SHADOW_TEMPLATE = `<style>:host{--bg:#fdfefe;--ink:#132e43;--muted:#576e7d;--soft:#edf3f6;--line:#dbe6eb;--accent:#076b7c;--on:#fff;--surface:255,255,255;color-scheme:light}
*{box-sizing:border-box;font:inherit;letter-spacing:normal;word-break:normal}
[hidden]{display:none!important}
dialog{margin:auto;padding:0;border:0;border-radius:26px;width:min(446px,calc(100vw - 24px));max-width:none;max-height:calc(100vh - 24px);max-height:calc(100dvh - 24px);background:var(--bg);color:var(--ink);box-shadow:0 20px 70px #04192c40;font:14px/1.45 system-ui,"Microsoft YaHei",sans-serif;overflow:hidden}
dialog::backdrop{background:#06162666;backdrop-filter:blur(6px)}
#main{display:flex;flex-flow:column;max-height:inherit}
header,footer,.info,label,#bar{display:flex;align-items:center;justify-content:space-between}
header{padding:15px 20px 12px}
footer{padding:12px 20px 16px;border-top:1px solid var(--line);gap:12px}
.body{padding:0 20px 12px;overflow:auto;overscroll-behavior:contain;scrollbar-width:thin}
button{cursor:pointer;background:transparent;color:inherit;border:none;padding:0;font-weight:600;min-height:40px;display:inline-flex;align-items:center;justify-content:center;gap:7px;border-radius:12px;-webkit-tap-highlight-color:transparent}
button:active{opacity:.75}
button:focus-visible,input:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
button:disabled{opacity:.55;cursor:wait}
h1,h2,b,strong{margin:0;font-weight:700}
h1{font-size:21px}
h2{font-size:14px;margin:15px 0 9px}
svg{width:20px;height:20px;fill:none;stroke:currentColor;stroke-width:1.8;stroke-linejoin:round;stroke-linecap:round}
#close,#full{min-height:34px;width:34px;border-radius:50%;background:var(--soft)}
#preview{height:clamp(108px,18vh,162px);position:relative;border-radius:18px;isolation:isolate;overflow:hidden;background:var(--soft);display:grid;place-items:center}
#sample,#tint,#picture,#filter{position:absolute;inset:0;pointer-events:none}
#example{position:relative;display:grid;gap:7px;padding:11px 16px 14px;width:56%;max-width:174px;border-radius:14px;box-shadow:0 4px 16px #06213b26;font-size:11px;font-weight:650}
#example b{font-size:15px;text-align:center}
#dots{display:flex;gap:3px;justify-content:space-between}
#dots i{width:7px;height:7px;border-radius:50%;background:#d8a64c}
#dots i:nth-child(-n+4){background:#66b741}
#dots i:nth-last-child(-n+3){background:#ea8143}
#full{position:absolute;right:8px;bottom:8px;background:#0c1d3280;color:white}
#full svg{width:16px}
#swatches{display:grid;grid-template-columns:repeat(5,1fr);gap:10px;margin:16px 0 12px}
#swatches button{display:grid;grid-template-rows:48px auto;grid-template-columns:1fr;gap:6px;color:var(--muted);font-size:12px}
#swatches i{display:grid;place-items:center;background:var(--soft);height:100%;width:100%;border-radius:11px;box-shadow:inset 0 0 0 1px #33445515}
#swatches [aria-pressed=true] i{outline:2px solid var(--accent);outline-offset:2px}
#swatches [aria-pressed=true]{color:var(--accent)}
#pick{width:100%;border:1px solid var(--line);height:43px;color:var(--accent)}
p{margin:7px 0 0;font-size:12px;color:var(--muted)}
#msg:not(:empty){color:var(--accent);padding:6px 0;font-size:13px}
#msg:empty{margin:0}
#modes{display:flex;padding:4px;background:var(--soft);border-radius:13px}
#modes button{flex:1;min-height:34px;font-size:13px}
#modes [aria-pressed=true]{background:var(--bg);box-shadow:0 2px 5px #13293a15;color:var(--accent);border-radius:10px}
#adjust{width:100%;color:var(--accent)}
label{font-weight:600;margin-top:14px}
output{color:var(--accent);font-variant-numeric:tabular-nums}
input[type=range]{width:100%;margin:0;display:block;height:28px;accent-color:var(--accent);cursor:pointer}
#reset{color:var(--muted);min-width:85px}
.strong{min-height:44px;padding:0 24px;background:var(--accent);color:var(--on);width:55%}
dialog.view{width:100vw;height:100vh;height:100dvh;max-height:none;border-radius:0}
#stage,#frame{position:absolute;inset:0;touch-action:none;user-select:none;overflow:hidden;background:rgb(var(--surface))}
#bar,#zoomPanel{position:absolute;z-index:1;left:50%;transform:translateX(-50%);width:min(96%,500px);background:#0a1a2acf;border-radius:18px;padding:4px 12px;color:white;backdrop-filter:blur(12px)}
#bar{top:max(10px,env(safe-area-inset-top))}
#stage button{padding-inline:8px;color:#acf3f5}
#zoomPanel{bottom:max(12px,env(safe-area-inset-bottom));padding:8px 16px 14px;font-size:13px}
#zoom{accent-color:#6ee3ef}
#typography{margin-top:16px;padding-top:12px;border-top:1px solid var(--line)}
#typography h2{margin-top:0}
#fontColors{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-top:8px}
#fontColors button{min-height:32px;padding:0 10px;border-radius:10px;background:var(--soft);font-size:12px;gap:6px;color:var(--ink)}
#fontColors button[aria-pressed=true]{outline:2px solid var(--accent);outline-offset:1px;color:var(--accent)}
#fontColors .dot{width:14px;height:14px;border-radius:50%;border:1px solid #33445530;flex:none}
#fontColorCustomWrap{display:inline-flex;align-items:center;gap:6px;min-height:32px;padding:0 10px;border-radius:10px;background:var(--soft);font-size:12px;font-weight:600;cursor:pointer}
#fontColorCustomWrap input[type=color]{width:20px;height:20px;padding:0;border:0;background:transparent;cursor:pointer}
@media(max-width:356px){.body{padding-inline:14px}#swatches{gap:7px}#swatches button{grid-template-rows:40px auto}#zoomPanel{font-size:12px}}
@media(prefers-color-scheme:dark){:host{--bg:#16232f;--ink:#ecf3fa;--soft:#243744;--muted:#adc2cf;--line:#334958;--accent:#83dedb;--on:#11242b;--surface:14,24,35;color-scheme:dark}}
</style><dialog aria-labelledby="heading">
 <section id="main">
  <header><h1 id="heading">外观与背景</h1><button id="close" aria-label="取消并关闭"><svg viewBox="0 0 24 24"><path d="M6 6L18 18M18 6L6 18"/></svg></button></header>
  <div class="body">
   <div id="preview" aria-label="效果预览"><div id="sample"></div><div id="tint"></div>
    <div id="example"><b>出站设置</b><span>国外出口</span><div id="dots"></div></div>
    <button id="full" aria-label="全屏预览"><svg viewBox="0 0 24 24"><path d="M4 9V4h5m6 0h5v5m0 6v5h-5m-6 0H4v-5"/></svg></button>
   </div>
   <div id="swatches" role="group" aria-label="主题"></div>
   <input id="file" hidden type="file" accept="image/jpeg,image/png,image/webp,image/gif,image/avif">
   <button id="pick"><svg viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="10" r="1.6"/><path d="m4 17 4-3 3 2 5-5 5 5"/></svg><span>选择背景图片</span></button>
   <p id="hint">图片仅保存在当前应用或浏览器，最大 20 MiB。</p>
   <div id="custom" hidden>
    <h2>图片显示方式</h2>
    <div id="modes" role="group" aria-label="图片显示方式">
     <button data-mode="fill">裁剪铺满</button><button data-mode="fit">完整显示</button><button data-mode="stretch">拉伸铺满</button>
    </div>
    <button id="adjust" hidden>调整裁剪位置</button>
   </div>
   <div id="sliders">
    <label for="veil">背景遮罩<output for="veil"></output></label><input type="range" id="veil" min="0" max="100" step="1">
    <label for="glass">卡片不透明度<output for="glass"></output></label><input type="range" id="glass" min="0" max="100" step="1">
    <label for="tile">子卡片与边框不透明度<output for="tile"></output></label><input type="range" id="tile" min="0" max="100" step="1">
   </div>
   <div id="typography">
    <h2>文字样式</h2>
    <label for="fontSize">字体大小<output for="fontSize"></output></label><input type="range" id="fontSize" min="80" max="140" step="5">
    <label for="fontColorPicker">字体颜色<output id="fontColorOut"></output></label>
    <div id="fontColors" role="group" aria-label="字体颜色预设"></div>
   </div>
   <p id="msg" role="status"></p>
  </div>
  <footer><button id="reset">恢复默认</button><button id="apply" class="strong">保存并应用</button></footer>
 </section>
 <section id="stage" hidden>
  <div id="frame"><div id="picture"></div><div id="filter"></div></div>
  <div id="bar"><button id="back">取消</button><strong id="stageTitle">预览</strong><button id="finish">完成</button></div>
  <div id="zoomPanel"><div class="info"><b id="rate">1.0×</b><span>拖动图片 · 双指缩放</span><button id="center">重置裁剪</button></div>
  <input id="zoom" type="range" min="1" max="4" step=".01" value="1" aria-label="缩放"></div>
 </section>
</dialog>`

export function initPersonalize() {
  const doc = document
  const html = doc.documentElement
  const app = doc.querySelector('#app')
  if (!app || doc.getElementById('sfm-personalize')) return

  const paper = doc.createElement('div')
  paper.id = 'sfm-paper'
  paper.hidden = true
  paper.setAttribute('aria-hidden', 'true')
  paper.innerHTML = '<div></div><div></div>'
  doc.body.insertBefore(paper, app)

  const host = doc.createElement('div')
  host.id = 'sfm-personalize'
  doc.body.append(host)
  const shadow = host.attachShadow({ mode: 'open' })
  shadow.innerHTML = SHADOW_TEMPLATE

  const $ = (s) => shadow.querySelector('#' + s)
  const dlg = shadow.querySelector('dialog')
  const dark = matchMedia('(prefers-color-scheme: dark)')
  const art = ['', sceneSvg(1), sceneSvg(2), sceneSvg(3)]

  const defaults = () => ({
    theme: 0,
    veil: 18,
    glass: 68,
    tile: 46,
    fontSize: 100,
    fontColor: '',
    layoutVersion: 2,
    mode: 'fill',
    x: 0.5,
    y: 0.5,
    z: 1,
    image: '',
    blob: null,
    w: 0,
    h: 0,
    updatedAt: 0,
  })

  function isDefaultState(p) {
    return !p.theme && !hasCustomImage(p) && p.fontSize === 100 && !p.fontColor
  }

  let saved = defaults()
  let draft
  let view
  let busy = false
  let initialFocus
  let db
  let storage = 'idb'
  let warning = ''
  let serverBgApi = true

  function getAuthKey() {
    try {
      return localStorage.getItem('key') || ''
    } catch {
      return ''
    }
  }

  async function dataUrlToBlob(url) {
    const r = await fetch(url)
    return r.blob()
  }

  async function pullServerBg() {
    const key = getAuthKey()
    if (!key) return null
    try {
      const res = await fetch('/api/maho/background', { headers: { authorization: key } })
      if (res.status === 404) {
        serverBgApi = false
        return null
      }
      if (!res.ok) return null
      const data = await res.json()
      if (!data || data.empty) return null
      const next = { ...data, blob: null }
      if (typeof data.image === 'string' && data.image.startsWith('data:image/') && storage === 'idb') {
        try {
          next.blob = await dataUrlToBlob(data.image)
          next.image = ''
        } catch {
          // keep data URL fallback
        }
      }
      return clean(next)
    } catch {
      return null
    }
  }

  async function pushServerBg(val) {
    const key = getAuthKey()
    if (!key || !serverBgApi) return false
    try {
      if (isDefaultState(val)) {
        const res = await fetch('/api/maho/background', { method: 'DELETE', headers: { authorization: key } })
        if (res.status === 404) {
          serverBgApi = false
          return false
        }
        return res.ok
      }
      const payload = {
        theme: val.theme,
        veil: val.veil,
        glass: val.glass,
        tile: val.tile,
        fontSize: val.fontSize,
        fontColor: val.fontColor,
        layoutVersion: 2,
        mode: val.mode,
        x: val.x,
        y: val.y,
        z: val.z,
        w: val.w,
        h: val.h,
      }
      if (val.blob) payload.image = await blobToDataUrl(val.blob)
      else if (val.image) payload.image = val.image
      const res = await fetch('/api/maho/background', {
        method: 'PUT',
        headers: { authorization: key, 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      })
      if (res.status === 404) {
        serverBgApi = false
        return false
      }
      return res.ok
    } catch {
      return false
    }
  }

  // Version display bar (Module / Panel / Core) + default password alert
  const localPanelVer = (doc.querySelector('meta[name="sfm-panel-version"]')?.content || '').trim()
  const verBar = doc.createElement('div')
  verBar.id = 'sfm-versions'
  verBar.setAttribute('aria-label', '版本信息')
  let mahoInfo = null
  let mahoKey = ''
  let mahoLoading = false

  function formatCoreVer(v) {
    const s = String(v || '').trim()
    if (!s) return '未知'
    return /^sing-box/i.test(s) ? s : 'sing-box ' + s
  }

  function renderVersions(info) {
    const modVer = String(info?.moduleVersion || info?.version || '').trim() || '未知'
    const panelVer = localPanelVer || String(info?.panelVersion || '').trim() || '未知'
    const coreVer = formatCoreVer(info?.coreVersion)
    const modTip = []
    if (info?.moduleVersionCode) modTip.push('versionCode: ' + info.moduleVersionCode)
    if (info?.daemonVersion && info.daemonVersion !== modVer) modTip.push('守护进程: ' + info.daemonVersion)
    const rows = [
      ['模块', modVer, modTip.join(' · ')],
      ['面板', panelVer, ''],
      ['核心', coreVer, ''],
    ]
    verBar.textContent = ''
    for (const [k, v, tip] of rows) {
      const item = doc.createElement('span')
      item.className = 'sfm-v-item'
      if (tip) item.title = tip
      const lk = doc.createElement('span')
      lk.className = 'sfm-v-k'
      lk.textContent = k
      const lv = doc.createElement('span')
      lv.className = 'sfm-v-v'
      lv.textContent = v
      item.append(lk, lv)
      verBar.append(item)
    }
  }
  renderVersions(null)

  async function fetchMahoInfo() {
    const key = getAuthKey()
    if (!key) return
    if (mahoLoading || (mahoInfo && mahoKey === key)) return
    mahoLoading = true
    try {
      const res = await fetch('/api/maho', { headers: { authorization: key } })
      if (!res.ok) return
      const info = await res.json()
      if (!info) return
      mahoInfo = info
      mahoKey = key
      renderVersions(info)
      if (
        sessionStorage.getItem('sfm.secWarnDismissed') !== '1' &&
        (info.defaultPassword === true || info.authorizationKey === 'node')
      ) {
        if (!doc.getElementById('sfm-sec-warn')) {
          const bar = doc.createElement('div')
          bar.id = 'sfm-sec-warn'
          bar.setAttribute('role', 'alert')
          bar.innerHTML =
            '<span>安全提示：当前仍在使用默认口令 <b>node</b>，请尽快在「模块设置」中修改口令。</span><button type="button">知道了</button>'
          bar.querySelector('button').onclick = () => {
            try {
              sessionStorage.setItem('sfm.secWarnDismissed', '1')
            } catch {
              // ignore
            }
            bar.remove()
          }
          doc.body.append(bar)
        }
      }
    } catch {
      // ignore
    } finally {
      mahoLoading = false
    }
  }

  const blobUrls = new Map()
  function hasCustomImage(p) {
    return Boolean(p && (p.blob || p.image))
  }
  function getBlobUrl(blob) {
    if (!blob) return ''
    let url = blobUrls.get(blob)
    if (!url) {
      url = URL.createObjectURL(blob)
      blobUrls.set(blob, url)
    }
    return url
  }
  function pruneBlobUrls() {
    const keep = new Set([saved?.blob, draft?.blob, view?.blob].filter(Boolean))
    for (const [b, url] of blobUrls) {
      if (!keep.has(b)) {
        URL.revokeObjectURL(url)
        blobUrls.delete(b)
      }
    }
  }
  function blobToDataUrl(blob) {
    return new Promise((resolve, reject) => {
      const fr = new FileReader()
      fr.onload = () => resolve(String(fr.result || ''))
      fr.onerror = () => reject(fr.error || new Error('read error'))
      fr.readAsDataURL(blob)
    })
  }
  function canvasToBlob(cv, type, quality) {
    return new Promise((resolve) => cv.toBlob((b) => resolve(b), type, quality))
  }
  async function encodeCanvas(cv) {
    let blob = await canvasToBlob(cv, 'image/webp', 0.9)
    if (!blob || blob.type !== 'image/webp') {
      const jpg = await canvasToBlob(cv, 'image/jpeg', 0.88)
      if (jpg && jpg.size) blob = jpg
    }
    if (!blob || !blob.size) throw new Error('encode failed')
    return blob
  }

  function clean(v) {
    const d = defaults()
    if (!v || typeof v !== 'object') return d
    for (const [k, min, max] of [
      ['veil', 0, 100],
      ['glass', 0, 100],
      ['tile', 0, 100],
      ['fontSize', 80, 140],
      ['x', 0, 1],
      ['y', 0, 1],
      ['z', 1, 4],
    ]) {
      if (Number.isFinite(v[k])) d[k] = clamp(v[k], min, max)
    }
    if (typeof v.fontColor === 'string' && HEX_COLOR_RE.test(v.fontColor.trim())) {
      d.fontColor = v.fontColor.trim().toLowerCase()
    }
    if (v.mode === 'fit' && !v.layoutVersion) Object.assign(d, { x: 0.5, y: 0.5, z: 1 })
    else if (['fit', 'fill', 'stretch'].includes(v.mode)) d.mode = v.mode
    if (
      v.blob instanceof Blob &&
      v.blob.size > 0 &&
      /^image\/(jpeg|png|webp)$/.test(v.blob.type) &&
      Number.isFinite(v.w) &&
      Number.isFinite(v.h) &&
      v.w > 0 &&
      v.h > 0
    ) {
      Object.assign(d, { blob: v.blob, image: '', w: v.w, h: v.h })
    } else if (
      typeof v.image === 'string' &&
      /^data:image\/(jpeg|png|webp);base64,[a-zA-Z0-9+/]+=*$/.test(v.image) &&
      Number.isFinite(v.w) &&
      Number.isFinite(v.h) &&
      v.w > 0 &&
      v.h > 0
    ) {
      Object.assign(d, { image: v.image, blob: null, w: v.w, h: v.h })
    }
    if (Number.isInteger(v.theme) && v.theme >= 0 && v.theme <= (hasCustomImage(d) ? 4 : 3)) d.theme = v.theme
    if (Number.isFinite(v.updatedAt) && v.updatedAt > 0) d.updatedAt = v.updatedAt
    return d
  }

  async function store(value) {
    if (storage === 'local') {
      if (value === undefined) return JSON.parse(localStorage.getItem(FALLBACK_KEY) || 'null')
      if (isDefaultState(value)) {
        localStorage.removeItem(FALLBACK_KEY)
        return
      }
      const record = { ...value, blob: null }
      if (value.blob) record.image = await blobToDataUrl(value.blob)
      localStorage.setItem(FALLBACK_KEY, JSON.stringify(record))
      return
    }
    const payload = value === undefined ? undefined : value.blob ? { ...value, image: '' } : value
    return new Promise((resolve, reject) => {
      const tx = db.transaction('items', payload === undefined ? 'readonly' : 'readwrite')
      const s = tx.objectStore('items')
      const req =
        payload === undefined
          ? s.get('theme')
          : isDefaultState(payload)
            ? s.delete('theme')
            : s.put(payload, 'theme')
      tx.oncomplete = () => resolve(req.result)
      tx.onabort = tx.onerror = () => reject(tx.error)
    })
  }

  async function init() {
    try {
      db = await new Promise((resolve, reject) => {
        const req = indexedDB.open('sfm.background.v1', 1)
        req.onupgradeneeded = () => req.result.createObjectStore('items')
        req.onsuccess = () => resolve(req.result)
        req.onerror = req.onblocked = () => reject(req.error)
      })
      saved = clean(await store())
    } catch {
      storage = 'local'
      try {
        saved = clean(await store())
      } catch {
        warning = '当前浏览器不允许本地存储。'
      }
    }
    render(saved)
    pullServerBg().then(async (remote) => {
      if (remote && (!saved.updatedAt || remote.updatedAt > saved.updatedAt || (isDefaultState(saved) && !isDefaultState(remote)))) {
        saved = remote
        pruneBlobUrls()
        try {
          await store(saved)
        } catch {
          // ignore
        }
        if (!draft) render(saved)
      }
    })
    fetchMahoInfo()
  }

  function geom(a, w, h) {
    const s = Math.max(w / a.w, h / a.h) * a.z
    const W = a.w * s
    const H = a.h * s
    return { W, H, dx: Math.max(0, W - w), dy: Math.max(0, H - h) }
  }

  const painted = new WeakMap()
  function paint(el, p, wall = false) {
    const url = p.theme === 4 ? (p.blob ? getBlobUrl(p.blob) : p.image) : art[p.theme]
    if (painted.get(el) !== url) {
      el.style.backgroundImage = url ? 'url("' + url + '")' : 'none'
      el.style.backgroundRepeat = 'no-repeat'
      painted.set(el, url)
    }
    el.style.backgroundPosition = 'center'
    el.style.backgroundSize = 'cover'
    if (p.theme === 4) {
      if (p.mode === 'fill') {
        if (p.z > 1) {
          const { W, H } = geom(p, el.clientWidth, el.clientHeight)
          el.style.backgroundSize = `${W}px ${H}px`
        }
        el.style.backgroundPosition = `${p.x * 100}% ${p.y * 100}%`
      } else {
        el.style.backgroundSize = p.mode === 'stretch' ? '100% 100%' : 'contain'
      }
    }
    if (wall) el.style.backgroundColor = dark.matches ? '#0e1823' : '#f6f9fc'
  }

  function tint(el, p) {
    el.style.backgroundColor = dark.matches ? '#0e1823' : '#fff'
    el.style.opacity = p.theme ? p.veil / 100 : 0
  }

  function render(p) {
    html.classList.toggle('sfm-themed', !!p.theme)
    html.classList.toggle('sfm-custom-font', p.fontSize !== 100)
    html.classList.toggle('sfm-custom-color', !!p.fontColor)
    paper.hidden = !p.theme
    html.style.setProperty('--sfm-tone', THEME_COLORS[p.theme][0])
    html.style.setProperty('--sfm-light', THEME_COLORS[p.theme][1])
    html.style.setProperty('--sfm-a', p.glass / 100)
    html.style.setProperty('--sfm-t', p.tile / 100)
    html.style.setProperty('--sfm-font-scale', p.fontSize / 100)
    if (p.fontColor) html.style.setProperty('--sfm-font-color', p.fontColor)
    else html.style.removeProperty('--sfm-font-color')
    paint(paper.firstChild, p, true)
    tint(paper.lastChild, p)
  }

  $('dots').innerHTML = '<i></i>'.repeat(12)
  THEME_NAMES.forEach((name, i) => {
    const b = doc.createElement('button')
    b.innerHTML = '<i></i>' + name
    b.onclick = () => {
      if (i === 4 && !hasCustomImage(draft)) {
        $('file').click()
        return
      }
      draft.theme = i
      update()
    }
    $('swatches').append(b)
  })

  const fontColorButtons = []
  FONT_COLOR_PRESETS.forEach(({ label, value }) => {
    const b = doc.createElement('button')
    b.type = 'button'
    b.dataset.color = value
    if (value) {
      const dot = doc.createElement('i')
      dot.className = 'dot'
      dot.style.backgroundColor = value
      b.append(dot)
    }
    b.append(doc.createTextNode(label))
    b.onclick = () => {
      draft.fontColor = value
      update()
    }
    fontColorButtons.push(b)
    $('fontColors').append(b)
  })
  const customColorWrap = doc.createElement('label')
  customColorWrap.id = 'fontColorCustomWrap'
  customColorWrap.style.marginTop = '0'
  const colorPicker = doc.createElement('input')
  colorPicker.type = 'color'
  colorPicker.id = 'fontColorPicker'
  colorPicker.value = '#162e43'
  colorPicker.oninput = () => {
    draft.fontColor = colorPicker.value.toLowerCase()
    update()
  }
  customColorWrap.append(colorPicker, doc.createTextNode('自定义'))
  $('fontColors').append(customColorWrap)

  function update() {
    render(draft)
    ;[...$('swatches').children].forEach((b, i) => {
      b.setAttribute('aria-pressed', i === draft.theme)
      const thumb = b.firstChild
      if (i === 4) thumb.innerHTML = hasCustomImage(draft) ? '' : ICON_SVG
      paint(thumb, { ...draft, theme: i, mode: 'fill', x: 0.5, y: 0.5, z: 1, w: draft.w || 1, h: draft.h || 1 })
    })
    $('pick').lastChild.textContent = hasCustomImage(draft) ? '更换背景图片' : '选择背景图片'
    $('hint').textContent =
      getAuthKey() && serverBgApi
        ? '已登录时自动同步到本机后端，App 与浏览器共享；最大 20 MiB。'
        : '图片仅保存在当前应用或浏览器，最大 20 MiB。'
    $('custom').hidden = draft.theme !== 4
    $('adjust').hidden = draft.mode !== 'fill'
    for (const b of $('modes').children) b.setAttribute('aria-pressed', b.dataset.mode === draft.mode)
    $('sliders').hidden = !draft.theme
    for (const k of ['veil', 'glass', 'tile', 'fontSize']) {
      $(k).value = draft[k]
      $(k).previousElementSibling.firstElementChild.value = draft[k] + '%'
    }
    const fc = draft.fontColor || ''
    $('fontColorOut').value = fc ? fc.toUpperCase() : '自动'
    colorPicker.value = fc || THEME_COLORS[draft.theme][Number(dark.matches)]
    for (const b of fontColorButtons) {
      b.setAttribute('aria-pressed', b.dataset.color === fc)
    }
    paint($('sample'), draft)
    tint($('tint'), draft)
    const ex = $('example')
    ex.style.backgroundColor = 'rgba(var(--surface),' + (draft.theme ? draft.glass / 100 : 1) + ')'
    ex.style.border = draft.theme ? '1px solid rgba(var(--surface),' + draft.tile / 100 + ')' : 'none'
    ex.style.color = fc || THEME_COLORS[draft.theme][Number(dark.matches)]
    const fScale = draft.fontSize / 100
    ex.style.fontSize = (11 * fScale).toFixed(1) + 'px'
    ex.querySelector('b').style.fontSize = (15 * fScale).toFixed(1) + 'px'
    $('msg').textContent = warning
  }

  for (const k of ['veil', 'glass', 'tile', 'fontSize']) {
    $(k).oninput = () => {
      draft[k] = Number($(k).value)
      update()
    }
  }
  for (const b of $('modes').children) {
    b.onclick = () => {
      draft.mode = b.dataset.mode
      update()
    }
  }

  function lock(v) {
    busy = v
    $('main').inert = v
    $('apply').disabled = v
  }

  $('pick').onclick = () => $('file').click()
  $('file').onchange = async (e) => {
    const f = e.target.files?.[0]
    e.target.value = ''
    if (!f) return
    if (!f.size || f.size > 20 * 1024 * 1024) {
      $('msg').textContent = '请选择不超过 20 MiB 的有效图片。'
      return
    }
    if (f.type && !/^image\/(png|jpeg|webp|gif|avif)$/.test(f.type)) {
      $('msg').textContent = '请选择 JPG、PNG、WebP、GIF 或 AVIF 图片。'
      return
    }
    lock(true)
    let url = ''
    let bitmap = null
    try {
      let src
      let nw
      let nh
      if (typeof createImageBitmap === 'function') {
        bitmap = await createImageBitmap(f)
        src = bitmap
        nw = bitmap.width
        nh = bitmap.height
      } else {
        url = URL.createObjectURL(f)
        const img = new Image()
        img.src = url
        await img.decode()
        src = img
        nw = img.naturalWidth
        nh = img.naturalHeight
      }
      if (!nw || !nh || nw * nh > 68000000) throw Error()
      const scale = Math.min(1, 2560 / Math.max(nw, nh))
      const cv = doc.createElement('canvas')
      cv.width = Math.max(1, Math.round(nw * scale))
      cv.height = Math.max(1, Math.round(nh * scale))
      const ctx = cv.getContext('2d')
      ctx.imageSmoothingQuality = 'high'
      ctx.drawImage(src, 0, 0, cv.width, cv.height)
      const blob = await encodeCanvas(cv)
      const w = cv.width
      const h = cv.height
      cv.width = cv.height = 0
      Object.assign(draft, { theme: 4, blob, image: '', w, h, mode: 'fill', x: 0.5, y: 0.5, z: 1 })
      pruneBlobUrls()
      update()
      $('msg').textContent = '已载入本地预览，保存后生效。'
    } catch {
      $('msg').textContent = '图片无法读取或尺寸太大，请换一张图片。'
    } finally {
      if (bitmap) bitmap.close()
      if (url) URL.revokeObjectURL(url)
      lock(false)
    }
  }

  const points = new Map()
  let gesture
  function track() {
    const [a, b] = [...points.values()]
    if (!a) return null
    return b ? { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2, span: Math.max(1, Math.hypot(a.x - b.x, a.y - b.y)) } : { ...a, span: 0 }
  }
  function stagePaint() {
    paint($('picture'), view, true)
    tint($('filter'), view)
    $('zoom').value = view.z
    $('rate').textContent = view.z.toFixed(2) + '×'
  }
  function zoom(z, from, to) {
    const w = $('frame').clientWidth
    const h = $('frame').clientHeight
    const old = geom(view, w, h)
    const ratio = clamp(z, 1, 4) / view.z
    view.z = clamp(z, 1, 4)
    const g = geom(view, w, h)
    view.x = g.dx ? clamp(((from.x + old.dx * view.x) * ratio - to.x) / g.dx) : 0.5
    view.y = g.dy ? clamp(((from.y + old.dy * view.y) * ratio - to.y) / g.dy) : 0.5
    stagePaint()
  }
  function zoomCenter(z) {
    const c = { x: $('frame').clientWidth / 2, y: $('frame').clientHeight / 2 }
    zoom(z, c, c)
  }

  const frame = $('frame')
  frame.onpointerdown = (e) => {
    if ($('zoomPanel').hidden || points.size >= 2) return
    frame.setPointerCapture(e.pointerId)
    points.set(e.pointerId, { x: e.clientX, y: e.clientY })
    gesture = track()
  }
  frame.onpointermove = (e) => {
    if (!points.has(e.pointerId)) return
    points.set(e.pointerId, { x: e.clientX, y: e.clientY })
    const current = track()
    if (!gesture || !current) {
      gesture = current
      return
    }
    zoom(view.z * (gesture.span ? current.span / gesture.span : 1), gesture, current)
    gesture = current
  }
  frame.onpointerup = frame.onpointercancel = frame.onlostpointercapture = (e) => {
    points.delete(e.pointerId)
    gesture = track()
  }
  frame.onwheel = (e) => {
    if (!$('zoomPanel').hidden) {
      e.preventDefault()
      zoomCenter(view.z * Math.exp(-e.deltaY * 0.002))
    }
  }
  $('zoom').oninput = () => zoomCenter(Number($('zoom').value))
  $('center').onclick = () => {
    Object.assign(view, { x: 0.5, y: 0.5, z: 1 })
    stagePaint()
  }

  function enter() {
    view = { ...draft }
    points.clear()
    $('main').hidden = true
    $('stage').hidden = false
    dlg.classList.add('view')
    const crop = view.theme === 4 && view.mode === 'fill'
    $('zoomPanel').hidden = !crop
    $('stageTitle').textContent = crop ? '裁剪铺满' : '背景预览'
    stagePaint()
    $('finish').focus()
  }
  function leave(keep) {
    if (keep) draft = view
    view = null
    points.clear()
    dlg.classList.remove('view')
    $('stage').hidden = true
    $('main').hidden = false
    pruneBlobUrls()
    update()
    $('full').focus()
  }
  $('full').onclick = $('adjust').onclick = enter
  $('back').onclick = () => leave(false)
  $('finish').onclick = () => leave(true)

  let previousOverflow
  function close() {
    if (busy) return
    if (view) {
      leave(false)
      return
    }
    dlg.close()
    html.style.overflow = previousOverflow
    render(saved)
    draft = null
    pruneBlobUrls()
    for (const el of [$('picture'), $('sample'), $('swatches').lastChild.firstChild]) {
      painted.delete(el)
      el.style.backgroundImage = 'none'
    }
    if (initialFocus?.isConnected) initialFocus.focus({ preventScroll: true })
  }
  $('close').onclick = close
  dlg.oncancel = (e) => {
    e.preventDefault()
    close()
  }
  dlg.onclick = (e) => {
    if (e.target === dlg) close()
  }
  $('reset').onclick = () => {
    if (hasCustomImage(draft) && !confirm('保存后将清除本面板保存的背景副本，手机相册原图不受影响。继续吗？')) return
    draft = defaults()
    pruneBlobUrls()
    update()
    $('msg').textContent = '点击「保存并应用」恢复默认。'
  }
  $('apply').onclick = async () => {
    if (busy) return
    lock(true)
    try {
      draft.updatedAt = Date.now()
      await store(draft)
      await pushServerBg(draft)
      saved = draft
      lock(false)
      close()
    } catch {
      lock(false)
      $('msg').textContent = '无法保存，请检查本地存储空间，或换一张较小的图片。'
    }
  }

  const ready = init()
  const open = doc.createElement('button')
  open.type = 'button'
  open.id = 'sfm-background-open'
  open.innerHTML = ICON_SVG + '外观'
  open.setAttribute('aria-label', '外观与背景')
  open.setAttribute('aria-haspopup', 'dialog')
  open.onclick = async (e) => {
    e.stopPropagation()
    await ready
    if (dlg.open) return
    draft = { ...saved }
    initialFocus = open
    previousOverflow = html.style.overflow
    html.style.overflow = 'hidden'
    dlg.showModal()
    $('main').querySelector('.body').scrollTop = 0
    update()
  }

  function mount() {
    const slot =
      app.querySelector('.outside>.setting, #clash_outside .footbar, .auth') ||
      (app.querySelector('.inner>.list') && app.querySelector('.outside>.footbar'))
    if (slot && !slot.contains(open)) {
      if (slot.matches('.auth')) slot.append(open)
      else if (slot.matches('.setting')) slot.prepend(open)
      else slot.insertBefore(open, slot.querySelector(':scope>button:last-of-type') || null)
    }
    const homeCard = app.querySelector('.outside>.controller')?.closest('.outside')
    if (homeCard) {
      verBar.classList.remove('in-settings')
      if (!homeCard.contains(verBar)) homeCard.append(verBar)
      fetchMahoInfo()
    } else {
      const titleEl = app.querySelector('.outside>.otitle')
      const titleTxt = titleEl?.textContent?.trim()
      if (titleEl && (titleTxt === '设置' || titleTxt === '模块设置')) {
        const card = titleEl.closest('.outside')
        if (card && !card.contains(verBar)) {
          verBar.classList.add('in-settings')
          card.insertBefore(verBar, card.querySelector(':scope>.footbar') || null)
        }
        fetchMahoInfo()
      }
    }
  }

  const ob = new MutationObserver(() => {
    if (!open.isConnected || !verBar.isConnected) mount()
  })
  ob.observe(app, { subtree: true, childList: true })
  mount()

  function refresh() {
    if (view) stagePaint()
    else if (draft) update()
    else render(saved)
  }
  window.addEventListener('resize', refresh)
  dark.addEventListener('change', refresh)
}
