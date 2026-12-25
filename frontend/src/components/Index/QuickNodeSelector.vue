<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import pfetch from 'pfetch'

const props = defineProps({
  port: { type: Number, required: true },
  secret: { type: String, default: '' },
  tls: { type: Boolean, default: false },
  sni: { type: String, default: '' },
})

const STORAGE_KEY = 'sfm.quickNodes.v1'
const DEFAULT_TEST_URL = 'https://www.gstatic.com/generate_204'
const MAX_RECENT = 10
const LOW_DELAY_MS = 200

const loadPrefs = () => {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY)
    if (!raw) return { group: '', sortBy: 'delay', recent: {} }
    const obj = JSON.parse(raw)
    return {
      group: typeof obj?.group === 'string' ? obj.group : '',
      sortBy: ['delay', 'name', 'default'].includes(obj?.sortBy) ? obj.sortBy : 'delay',
      recent: obj?.recent && typeof obj.recent === 'object' ? obj.recent : {},
    }
  } catch {
    return { group: '', sortBy: 'delay', recent: {} }
  }
}

const savePrefs = (prefs) => {
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(prefs))
  } catch {
    // ignore storage quota errors
  }
}

const readTestUrl = (group) => {
  try {
    const raw = window.localStorage.getItem('nodeTestSettings')
    if (raw) {
      const cfg = JSON.parse(raw)
      const gUrl = cfg?.groups?.[group]?.testUrl
      if (typeof gUrl === 'string' && gUrl.trim()) return gUrl.trim()
      if (typeof cfg?.testUrl === 'string' && cfg.testUrl.trim()) return cfg.testUrl.trim()
    }
  } catch {
    // ignore
  }
  return DEFAULT_TEST_URL
}

const prefs = loadPrefs()
const groupList = ref([])
const proxiesMap = ref({})
const selectedGroup = ref(prefs.group)
const sortBy = ref(prefs.sortBy)
const recentMap = ref(prefs.recent)

const sheetOpen = ref(false)
const searchQuery = ref('')
const activeTab = ref('all') // 'all' | 'recent' | 'low'
const loading = ref(false)
const testing = ref(false)
const switching = ref('')
const errorMsg = ref('')
const tipMsg = ref('')
const isCustomFontColor = ref(false)
const dragOffsetY = ref(0)

let clashFetch = null
let apiFetch = null
let retryTimer = null
let refreshTimer = null
let tipTimer = null
let unmounted = false
let dragStartY = 0
let dragging = false
let themeObserver = null

const buildClients = () => {
  const scheme = props.tls ? 'https' : 'http'
  const host = props.tls && props.sni ? props.sni : window.location.hostname
  clashFetch = new pfetch({
    baseUrl: `${scheme}://${host}:${props.port}`,
    headers: { authorization: `Bearer ${props.secret}` },
  })
  apiFetch = new pfetch({
    baseUrl: '/api/',
    headers: { authorization: window.localStorage.getItem('key') || '' },
  })
}

const syncThemeFlag = () => {
  isCustomFontColor.value = document.documentElement.classList.contains('sfm-custom-color')
}

const persistPrefs = () => {
  savePrefs({
    group: selectedGroup.value,
    sortBy: sortBy.value,
    recent: recentMap.value,
  })
}

const recordRecent = (group, name) => {
  if (!group || !name) return
  const cur = Array.isArray(recentMap.value[group]) ? recentMap.value[group] : []
  const next = [name, ...cur.filter((n) => n !== name)].slice(0, MAX_RECENT)
  recentMap.value = { ...recentMap.value, [group]: next }
  persistPrefs()
}

const reloadRecentFromStorage = () => {
  const latest = loadPrefs()
  if (latest.recent && typeof latest.recent === 'object') {
    recentMap.value = latest.recent
  }
}

const showTip = (msg, ms = 2200) => {
  clearTimeout(tipTimer)
  tipMsg.value = msg
  tipTimer = setTimeout(() => {
    tipMsg.value = ''
  }, ms)
}

const resolveNodeDelay = (name, visited = new Set()) => {
  if (!name || visited.has(name)) return 0
  visited.add(name)
  const item = proxiesMap.value[name]
  if (!item) return 0
  const typ = String(item.type || '').toLowerCase()
  if ((typ === 'selector' || typ === 'urltest') && item.now) {
    return resolveNodeDelay(item.now, visited)
  }
  if (Array.isArray(item.history) && item.history.length > 0) {
    const last = item.history[item.history.length - 1]
    if (last && typeof last.delay === 'number') {
      return last.delay === 0 ? -1 : last.delay
    }
  }
  return 0
}

const currentGroupObj = computed(() => proxiesMap.value[selectedGroup.value] || null)
const currentGroupType = computed(() => String(currentGroupObj.value?.type || '').toLowerCase())
const isAutoGroup = computed(() => currentGroupType.value === 'urltest')
const currentNode = computed(() => currentGroupObj.value?.now || '')
const currentDelay = computed(() => {
  if (testing.value) return 0
  return resolveNodeDelay(currentNode.value)
})

const formatDelay = (delay, isTesting = false) => {
  if (isTesting) return '测速中'
  if (delay === -1) return '超时'
  if (delay > 0) return `${delay}ms`
  return '--'
}

const delayClass = (delay, isTesting = false) => {
  if (isTesting) return 'd-testing'
  if (delay === -1) return 'd-timeout'
  if (delay > 0 && delay <= 100) return 'd-fast'
  if (delay > 100 && delay <= 200) return 'd-mid'
  if (delay > 200 && delay <= 500) return 'd-slow'
  if (delay > 500) return 'd-high'
  return 'd-none'
}

const nodeTypeLabel = (name) => {
  const typ = String(proxiesMap.value[name]?.type || '').toLowerCase()
  switch (typ) {
    case 'selector': return '策略组'
    case 'urltest': return '自动'
    case 'direct': return '直连'
    case 'block': return '阻断'
    default: return ''
  }
}

const filteredNodes = computed(() => {
  const grp = currentGroupObj.value
  if (!grp || !Array.isArray(grp.all)) return []
  let names = grp.all.filter((n) => String(proxiesMap.value[n]?.type || '').toLowerCase() !== 'dns')

  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    names = names.filter((n) => n.toLowerCase().includes(q))
  }

  if (activeTab.value === 'recent') {
    const rec = Array.isArray(recentMap.value[selectedGroup.value]) ? recentMap.value[selectedGroup.value] : []
    const validSet = new Set(names)
    names = rec.filter((n) => validSet.has(n))
  } else if (activeTab.value === 'low') {
    names = names.filter((n) => {
      const d = resolveNodeDelay(n)
      return d > 0 && d <= LOW_DELAY_MS
    })
  }

  const enriched = names.map((name, idx) => ({
    name,
    idx,
    delay: resolveNodeDelay(name),
    selected: name === currentNode.value,
    badge: nodeTypeLabel(name),
  }))

  const effectiveSort = activeTab.value === 'recent' ? 'default' : activeTab.value === 'low' ? 'delay' : sortBy.value
  if (effectiveSort === 'delay') {
    enriched.sort((a, b) => {
      const aOk = a.delay > 0
      const bOk = b.delay > 0
      if (aOk && !bOk) return -1
      if (!aOk && bOk) return 1
      if (aOk && bOk && a.delay !== b.delay) return a.delay - b.delay
      return a.idx - b.idx
    })
  } else if (effectiveSort === 'name') {
    enriched.sort((a, b) => a.name.localeCompare(b.name, 'zh-CN', { numeric: true }))
  }

  return enriched
})

const emptyHint = computed(() => {
  if (searchQuery.value.trim()) return '没有匹配的节点'
  if (activeTab.value === 'recent') return '暂无最近使用记录'
  if (activeTab.value === 'low') return '暂无低延迟节点（点右上角测速试试）'
  return '当前策略组暂无节点'
})

const pickDefaultGroup = (orderedGroups, liveMap) => {
  if (selectedGroup.value && orderedGroups.includes(selectedGroup.value)) return selectedGroup.value
  if (orderedGroups.includes('国外出口')) return '国外出口'
  const firstSelector = orderedGroups.find((g) => String(liveMap[g]?.type || '').toLowerCase() === 'selector')
  return firstSelector || orderedGroups[0] || ''
}

const fetchProxies = async (attempt = 0) => {
  if (unmounted || !clashFetch || !apiFetch) return
  if (attempt === 0 && groupList.value.length === 0) loading.value = true
  try {
    const [metaRes, liveRes] = await Promise.all([
      apiFetch.get('proxies', { responseType: 'json', timeout: 5000 }).catch(() => null),
      clashFetch.get('/proxies', { responseType: 'json', timeout: 6000 }),
    ])
    const live = liveRes?.data?.proxies || {}
    if (unmounted) return

    // Preserve exact group ordering configured in Outbound Settings
    const ordered = []
    const seen = new Set()
    const outbounds = metaRes?.data?.outbounds
    if (outbounds && typeof outbounds === 'object') {
      for (const tag of Object.keys(outbounds)) {
        const entry = live[tag]
        if (!entry) continue
        const typ = String(entry.type || outbounds[tag]?.type || '').toLowerCase()
        if (typ === 'selector' || typ === 'urltest') {
          ordered.push(tag)
          seen.add(tag)
        }
      }
    }
    for (const tag of Object.keys(live)) {
      if (seen.has(tag)) continue
      const typ = String(live[tag]?.type || '').toLowerCase()
      if (typ === 'selector' || typ === 'urltest') {
        ordered.push(tag)
      }
    }

    proxiesMap.value = live
    groupList.value = ordered
    const chosen = pickDefaultGroup(ordered, live)
    if (chosen !== selectedGroup.value) {
      selectedGroup.value = chosen
      persistPrefs()
    }
    errorMsg.value = ''
    reloadRecentFromStorage()
  } catch {
    if (unmounted) return
    if (attempt < 4) {
      clearTimeout(retryTimer)
      retryTimer = setTimeout(() => fetchProxies(attempt + 1), 800)
      return
    }
    errorMsg.value = '暂未连接到策略接口'
  } finally {
    if (!unmounted) loading.value = false
  }
}

const onGroupChange = () => {
  persistPrefs()
  activeTab.value = 'all'
  searchQuery.value = ''
  tipMsg.value = ''
}

const onSortChange = () => {
  persistPrefs()
}

const speedTestGroup = async (e) => {
  if (e) e.stopPropagation()
  const group = selectedGroup.value
  if (!group || testing.value || !clashFetch) return
  testing.value = true
  tipMsg.value = ''
  const testUrl = readTestUrl(group)
  try {
    await clashFetch.get(
      `/group/${encodeURIComponent(group)}/delay?timeout=5000&url=${encodeURIComponent(testUrl)}`,
      { responseType: 'json', timeout: 15000 }
    )
    await fetchProxies(5)
  } catch {
    // Fallback: probe individual nodes in bounded batches if group delay endpoint fails
    const names = (currentGroupObj.value?.all || []).filter(
      (n) => !['dns', 'block'].includes(String(proxiesMap.value[n]?.type || '').toLowerCase())
    )
    const batchSize = 12
    for (let i = 0; i < names.length; i += batchSize) {
      const batch = names.slice(i, i + batchSize)
      await Promise.all(
        batch.map((name) =>
          clashFetch
            .get(`/proxies/${encodeURIComponent(name)}/delay?timeout=5000&url=${encodeURIComponent(testUrl)}`, {
              responseType: 'json',
              timeout: 7000,
            })
            .catch(() => null)
        )
      )
    }
    await fetchProxies(5)
  } finally {
    if (!unmounted) testing.value = false
  }
}

const checkCircle = (group, name) => {
  let cursor = proxiesMap.value[name]
  const seen = new Set()
  while (cursor && ['selector', 'urltest'].includes(String(cursor.type || '').toLowerCase())) {
    if (cursor.now === group) return false
    if (!cursor.now || seen.has(cursor.now)) break
    seen.add(cursor.now)
    cursor = proxiesMap.value[cursor.now]
  }
  return true
}

const closeGroupConnections = async (group) => {
  if (!clashFetch) return
  try {
    const res = await clashFetch.get('/connections', { responseType: 'json', timeout: 3000 })
    const list = res?.data?.connections
    if (!Array.isArray(list)) return
    for (const c of list) {
      if (Array.isArray(c?.chains) && c.chains.includes(group) && c.id) {
        clashFetch.delete(`/connections/${encodeURIComponent(c.id)}`).catch(() => {})
      }
    }
  } catch {
    // non-fatal
  }
}

const selectNode = async (name) => {
  const group = selectedGroup.value
  if (!group || !name || switching.value || !clashFetch) return
  if (isAutoGroup.value) {
    showTip('自动选择策略组由核心自动切换')
    return
  }
  if (!checkCircle(group, name)) {
    showTip('这样会导致回环，不允许选择')
    return
  }
  if (name === currentNode.value) {
    closeSheet()
    return
  }

  const prevNow = currentNode.value
  switching.value = name
  tipMsg.value = ''

  // Optimistic update for snappy UI
  if (proxiesMap.value[group]) {
    proxiesMap.value = {
      ...proxiesMap.value,
      [group]: { ...proxiesMap.value[group], now: name },
    }
  }

  try {
    await clashFetch.put(`/proxies/${encodeURIComponent(group)}`, { name }, { timeout: 6000 })
    recordRecent(group, name)
    closeGroupConnections(group)
    closeSheet()
    fetchProxies(5)
  } catch {
    if (proxiesMap.value[group]) {
      proxiesMap.value = {
        ...proxiesMap.value,
        [group]: { ...proxiesMap.value[group], now: prevNow },
      }
    }
    showTip('切换节点失败，请检查核心状态')
  } finally {
    if (!unmounted) switching.value = ''
  }
}

const openSheet = () => {
  if (groupList.value.length === 0) {
    fetchProxies(0)
  } else {
    reloadRecentFromStorage()
    fetchProxies(5)
  }
  dragOffsetY.value = 0
  tipMsg.value = ''
  sheetOpen.value = true
  document.body.style.overflow = 'hidden'
}

const closeSheet = () => {
  sheetOpen.value = false
  dragOffsetY.value = 0
  dragging = false
  document.body.style.overflow = ''
}

const onKeyDown = (e) => {
  if (e.key === 'Escape' && sheetOpen.value) closeSheet()
}

const onDragStart = (e) => {
  dragging = true
  dragStartY = e.touches ? e.touches[0].clientY : e.clientY
}

const onDragMove = (e) => {
  if (!dragging) return
  const y = e.touches ? e.touches[0].clientY : e.clientY
  dragOffsetY.value = Math.max(0, y - dragStartY)
}

const onDragEnd = () => {
  if (!dragging) return
  dragging = false
  if (dragOffsetY.value > 80) closeSheet()
  else dragOffsetY.value = 0
}

const onVisibility = () => {
  if (document.visibilityState === 'visible' && !unmounted) {
    reloadRecentFromStorage()
    fetchProxies(5)
  }
}

const onStorage = (e) => {
  if (e.key === STORAGE_KEY) reloadRecentFromStorage()
}

watch(
  () => [props.port, props.secret, props.tls, props.sni],
  () => {
    buildClients()
    fetchProxies(0)
  }
)

onMounted(() => {
  syncThemeFlag()
  themeObserver = new MutationObserver(syncThemeFlag)
  themeObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })

  buildClients()
  fetchProxies(0)
  // Keep home quick node card synchronized with Outbound Settings
  refreshTimer = setInterval(() => {
    if (document.visibilityState === 'visible' && !testing.value && !switching.value) {
      fetchProxies(5)
    }
  }, 5000)

  window.addEventListener('keydown', onKeyDown)
  window.addEventListener('storage', onStorage)
  window.addEventListener('sfm-recent-node', reloadRecentFromStorage)
  document.addEventListener('visibilitychange', onVisibility)
})

onBeforeUnmount(() => {
  unmounted = true
  clearTimeout(retryTimer)
  clearTimeout(tipTimer)
  clearInterval(refreshTimer)
  if (themeObserver) themeObserver.disconnect()
  if (sheetOpen.value) document.body.style.overflow = ''
  window.removeEventListener('keydown', onKeyDown)
  window.removeEventListener('storage', onStorage)
  window.removeEventListener('sfm-recent-node', reloadRecentFromStorage)
  document.removeEventListener('visibilitychange', onVisibility)
})
</script>

<template>
  <div class="qn-card" v-if="groupList.length > 0 || loading || errorMsg">
    <template v-if="groupList.length > 0">
      <div class="qn-top">
        <label class="qn-select-wrap" @click.stop>
          <select v-model="selectedGroup" @change="onGroupChange" aria-label="选择策略组">
            <option v-for="g in groupList" :key="g" :value="g">{{ g }}</option>
          </select>
          <span class="qn-caret" aria-hidden="true">⌄</span>
        </label>
        <button
          type="button"
          class="qn-speed-btn"
          :class="{ testing }"
          :disabled="testing"
          @click="speedTestGroup"
        >
          <span class="qn-bolt" aria-hidden="true">⚡</span>
          <span>{{ testing ? '测速中' : '测速' }}</span>
        </button>
      </div>
      <button type="button" class="qn-current" @click="openSheet">
        <span class="qn-node-name">{{ currentNode || '未选择节点' }}</span>
        <span class="qn-meta">
          <span class="qn-delay" :class="delayClass(currentDelay, testing)">
            {{ formatDelay(currentDelay, testing) }}
          </span>
          <span class="qn-chevron" aria-hidden="true">›</span>
        </span>
      </button>
    </template>
    <div v-else class="qn-status-row" @click="fetchProxies(0)">
      <span>{{ loading ? '正在读取策略组...' : errorMsg }}</span>
      <span v-if="!loading" class="qn-retry">重试</span>
    </div>

    <Teleport to="body">
      <Transition name="qn-sheet">
        <div
          v-if="sheetOpen"
          class="qn-overlay"
          :class="{ 'qn-custom-color': isCustomFontColor }"
          @click.self="closeSheet"
        >
          <div
            class="qn-sheet"
            role="dialog"
            aria-modal="true"
            aria-label="选择节点"
            :style="dragOffsetY ? { transform: `translateY(${dragOffsetY}px)`, transition: 'none' } : {}"
          >
            <div
              class="qn-handle-zone"
              @touchstart.passive="onDragStart"
              @touchmove.passive="onDragMove"
              @touchend="onDragEnd"
              @mousedown="onDragStart"
              @mousemove="onDragMove"
              @mouseup="onDragEnd"
              @mouseleave="onDragEnd"
            >
              <div class="qn-handle"></div>
            </div>

            <div class="qn-sheet-header">
              <strong class="qn-sheet-title">选择节点</strong>
              <div class="qn-header-actions">
                <button
                  type="button"
                  class="qn-speed-btn"
                  :class="{ testing }"
                  :disabled="testing"
                  @click="speedTestGroup"
                >
                  <span class="qn-bolt" aria-hidden="true">⚡</span>
                  <span>{{ testing ? '测速中' : '测速' }}</span>
                </button>
                <button type="button" class="qn-close-btn" aria-label="关闭" @click="closeSheet">×</button>
              </div>
            </div>

            <div class="qn-search-wrap">
              <span class="qn-search-icon" aria-hidden="true">🔍</span>
              <input
                v-model="searchQuery"
                type="text"
                class="qn-search-input"
                placeholder="搜索节点或地区"
              />
              <button v-if="searchQuery" type="button" class="qn-clear-btn" aria-label="清空搜索" @click="searchQuery = ''">×</button>
            </div>

            <div class="qn-tabs" role="tablist">
              <button
                type="button"
                role="tab"
                :aria-selected="activeTab === 'all'"
                :class="{ active: activeTab === 'all' }"
                @click="activeTab = 'all'"
              >全部</button>
              <button
                type="button"
                role="tab"
                :aria-selected="activeTab === 'recent'"
                :class="{ active: activeTab === 'recent' }"
                @click="activeTab = 'recent'"
              >最近</button>
              <button
                type="button"
                role="tab"
                :aria-selected="activeTab === 'low'"
                :class="{ active: activeTab === 'low' }"
                @click="activeTab = 'low'"
              >低延迟</button>
            </div>

            <div class="qn-toolbar">
              <label class="qn-select-wrap">
                <select v-model="selectedGroup" @change="onGroupChange" aria-label="切换策略组">
                  <option v-for="g in groupList" :key="g" :value="g">{{ g }}</option>
                </select>
                <span class="qn-caret" aria-hidden="true">⌄</span>
              </label>
              <label class="qn-select-wrap qn-sort-wrap">
                <select v-model="sortBy" @change="onSortChange" aria-label="排序方式">
                  <option value="delay">延迟排序</option>
                  <option value="name">名称排序</option>
                  <option value="default">默认排序</option>
                </select>
                <span class="qn-caret" aria-hidden="true">⌄</span>
              </label>
            </div>

            <div v-if="tipMsg" class="qn-tip" role="status">{{ tipMsg }}</div>

            <div class="qn-list">
              <button
                v-for="item in filteredNodes"
                :key="item.name"
                type="button"
                class="qn-item"
                :class="{ selected: item.selected, busy: switching === item.name }"
                @click="selectNode(item.name)"
              >
                <span class="qn-item-main">
                  <span class="qn-item-name">{{ item.name }}</span>
                  <span v-if="item.badge" class="qn-item-badge">{{ item.badge }}</span>
                </span>
                <span class="qn-item-right">
                  <span class="qn-delay" :class="delayClass(item.delay, testing)">
                    {{ formatDelay(item.delay, testing) }}
                  </span>
                  <span v-if="item.selected" class="qn-check" aria-label="当前节点">✓</span>
                </span>
              </button>
              <div v-if="filteredNodes.length === 0" class="qn-empty">{{ emptyHint }}</div>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<style scoped lang="less">
@keyframes qnPulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.45; transform: scale(1.12); }
}

.qn-card {
  width: 100%;
  max-width: 440px;
  margin: 0.6em auto 0.4em;
  padding: 0.7em 0.9em;
  border-radius: 16px;
  border: 1px solid var(--main-color-33);
  background-color: rgba(255, 255, 255, 0.16);
  box-shadow: 0 2px 12px rgba(22, 61, 85, 0.08);
  display: flex;
  flex-direction: column;
  gap: 0.45em;
}

.qn-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6em;
}

.qn-select-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
  min-width: 0;
  color: var(--main-color);
  font-weight: 700;
  cursor: pointer;

  select {
    appearance: none;
    -webkit-appearance: none;
    border: none;
    outline: none;
    background: transparent;
    color: inherit;
    font-size: 0.92em;
    font-weight: 700;
    padding: 0.15em 1.25em 0.15em 0;
    cursor: pointer;
    flex: 0 1 auto;
    width: auto;
    max-width: 14em;
  }

  .qn-caret {
    position: absolute;
    right: 0.1em;
    top: 50%;
    transform: translateY(-58%);
    pointer-events: none;
    font-size: 1.05em;
    line-height: 1;
    opacity: 0.85;
  }
}

.qn-speed-btn {
  border: none;
  border-radius: 999px;
  padding: 0.22em 0.65em;
  background-color: var(--main-color-33);
  color: var(--main-color);
  font-size: 0.84em;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 0.22em;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color 0.2s, color 0.2s;

  &:hover:not(:disabled) {
    background-color: var(--focus-color-33);
    color: var(--focus-color);
  }

  &:disabled {
    cursor: wait;
    opacity: 0.8;
  }

  &.testing .qn-bolt {
    animation: qnPulse 0.8s ease-in-out infinite;
  }
}

.qn-current {
  width: 100%;
  border: none;
  border-radius: 10px;
  padding: 0.35em 0.2em 0.2em;
  background: transparent;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6em;
  cursor: pointer;
  text-align: left;
  color: var(--sfm-ink, inherit);

  &:hover {
    background-color: var(--main-color-33);
  }
}

.qn-node-name {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 1.02em;
  font-weight: 700;
  word-break: keep-all;
}

.qn-meta {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 0.35em;
}

.qn-chevron {
  font-size: 1.25em;
  line-height: 1;
  color: var(--main-color);
  opacity: 0.85;
}

.qn-delay {
  font-variant-numeric: tabular-nums;
  font-size: 0.86em;
  font-weight: 700;
  white-space: nowrap;
  word-break: keep-all;

  &.d-fast { color: var(--n-g, #67c23a); }
  &.d-mid { color: var(--n-y, #d4b75c); }
  &.d-slow { color: var(--n-o, #e67f3c); }
  &.d-high { color: var(--n-red, #f56c6c); }
  &.d-timeout, &.d-none { color: var(--n-r, #888888); }
  &.d-testing { color: var(--focus-color); }
}

.qn-status-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 0.88em;
  color: var(--main-color);
  cursor: pointer;
  padding: 0.2em 0.1em;

  .qn-retry {
    font-weight: 700;
    color: var(--focus-color);
  }
}

/* Honor custom background transparency */
:global(html.sfm-themed) .qn-card {
  background-color: rgba(var(--sfm-base), var(--sfm-t));
  border-color: rgba(var(--sfm-base), calc(var(--sfm-t) + 0.15));
  box-shadow: 0 2px 12px rgba(22, 61, 85, calc(var(--sfm-t) * 0.25));
}

:global(html.sfm-themed) .qn-card .qn-select-wrap select option {
  background: rgb(var(--sfm-base));
  color: var(--sfm-ink);
}

@media (prefers-color-scheme: dark) {
  .qn-card {
    background-color: rgba(14, 24, 35, 0.35);
  }
}
</style>

<style lang="less">
.qn-overlay {
  position: fixed;
  inset: 0;
  z-index: 9900;
  background: rgba(6, 22, 38, 0.42);
  display: flex;
  align-items: flex-end;
  justify-content: center;
  font-size: calc(15px * var(--sfm-font-scale, 1));
}

.qn-sheet {
  width: min(520px, 100vw);
  max-height: min(76vh, 660px);
  max-height: min(76dvh, 660px);
  border-radius: 22px 22px 0 0;
  padding: 0 16px calc(14px + var(--sfm-inset-bottom, env(safe-area-inset-bottom, 0px)));
  background: rgba(255, 255, 255, 0.92);
  color: #162e43;
  box-shadow: 0 -10px 40px rgba(4, 25, 44, 0.26);
  backdrop-filter: blur(18px);
  -webkit-backdrop-filter: blur(18px);
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow: hidden;
  transition: transform 0.22s ease-out;
}

html.sfm-themed .qn-sheet {
  background: rgba(var(--sfm-base, 255, 255, 255), max(0.8, var(--sfm-a, 0.85)));
  border-top: 1px solid rgba(var(--sfm-base, 255, 255, 255), calc(var(--sfm-t, 0.46) + 0.2));
  color: var(--sfm-ink, #162e43);
}

@media (prefers-color-scheme: dark) {
  .qn-sheet {
    background: rgba(18, 29, 41, 0.92);
    color: #eff6ff;
  }
}

.qn-overlay.qn-custom-color .qn-sheet,
.qn-overlay.qn-custom-color .qn-sheet :is(strong, select, input, .qn-item-name, .qn-close-btn, .qn-tabs button, .qn-select-wrap, .qn-speed-btn) {
  color: var(--sfm-font-color);
}

.qn-handle-zone {
  padding: 10px 0 4px;
  display: flex;
  justify-content: center;
  cursor: grab;
  touch-action: none;
}

.qn-handle {
  width: 44px;
  height: 4px;
  border-radius: 999px;
  background: var(--main-color-aa);
  opacity: 0.65;
}

.qn-sheet-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.qn-sheet-title {
  font-size: 1.15em;
  font-weight: 700;
  color: var(--main-color);
}

.qn-header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.qn-sheet .qn-speed-btn {
  border: none;
  border-radius: 999px;
  padding: 5px 12px;
  background: var(--main-color-33);
  color: var(--main-color);
  font-size: 0.88em;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
}

.qn-sheet .qn-speed-btn:hover:not(:disabled) {
  background: var(--focus-color-33);
  color: var(--focus-color);
}

.qn-close-btn {
  border: none;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background: var(--main-color-33);
  color: var(--main-color);
  font-size: 1.25em;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.qn-search-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 12px;
  background: var(--main-color-33);
}

.qn-search-icon {
  font-size: 0.92em;
  opacity: 0.8;
  flex: none;
}

.qn-search-wrap .qn-search-input {
  flex: 1 1 auto;
  min-width: 0;
  border: none !important;
  outline: none;
  background: transparent;
  font-size: 0.95em;
  color: inherit;
  padding: 0;
}

.qn-clear-btn {
  border: none;
  background: transparent;
  color: var(--main-color);
  font-size: 1.15em;
  line-height: 1;
  padding: 0 4px;
  cursor: pointer;
}

.qn-tabs {
  display: flex;
  gap: 8px;
}

.qn-tabs button {
  flex: 1;
  border: none;
  border-radius: 10px;
  padding: 6px 8px;
  font-size: 0.9em;
  font-weight: 700;
  background: transparent;
  color: var(--main-color);
  cursor: pointer;
  transition: background-color 0.2s, color 0.2s;
}

.qn-tabs button.active {
  background: var(--main-color-33);
  color: var(--focus-color);
}

.qn-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 0 2px;
}

.qn-toolbar .qn-select-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
  color: var(--main-color);
  font-weight: 700;
}

.qn-toolbar .qn-select-wrap select {
  appearance: none;
  -webkit-appearance: none;
  border: none !important;
  outline: none;
  background: transparent;
  color: inherit;
  font-size: 0.92em;
  font-weight: 700;
  padding: 2px 20px 2px 0;
  cursor: pointer;
  width: auto;
}

.qn-toolbar .qn-select-wrap select option {
  background: #fff;
  color: #162e43;
}

@media (prefers-color-scheme: dark) {
  .qn-toolbar .qn-select-wrap select option {
    background: #16232f;
    color: #eff6ff;
  }
}

.qn-toolbar .qn-caret {
  position: absolute;
  right: 2px;
  top: 50%;
  transform: translateY(-58%);
  pointer-events: none;
  font-size: 1.05em;
}

.qn-tip {
  font-size: 0.85em;
  font-weight: 600;
  color: var(--focus-color);
  background: var(--focus-color-33);
  padding: 6px 10px;
  border-radius: 10px;
  text-align: center;
}

.qn-list {
  flex: 1 1 auto;
  overflow-y: auto;
  overscroll-behavior: contain;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding-bottom: 4px;
}

.qn-item {
  width: 100%;
  border: 1px solid transparent;
  border-radius: 12px;
  padding: 10px 12px;
  background: transparent;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  text-align: left;
  cursor: pointer;
  color: inherit;
  transition: background-color 0.16s, border-color 0.16s;
}

.qn-item:hover {
  background: var(--main-color-33);
}

.qn-item.selected {
  background: var(--main-color-33);
  border-color: var(--main-color-aa);
}

.qn-item.busy {
  opacity: 0.65;
}

.qn-item-main {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 6px;
}

.qn-item-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
  font-size: 0.96em;
  word-break: keep-all;
}

.qn-item.selected .qn-item-name {
  font-weight: 700;
}

.qn-item-badge {
  flex: none;
  font-size: 0.72em;
  padding: 1px 6px;
  border-radius: 6px;
  background: var(--main-color-33);
  color: var(--main-color);
  font-weight: 700;
}

.qn-item-right {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.qn-sheet .qn-delay {
  font-variant-numeric: tabular-nums;
  font-size: 0.88em;
  font-weight: 700;
  white-space: nowrap;
}

.qn-sheet .qn-delay.d-fast { color: var(--n-g, #67c23a); }
.qn-sheet .qn-delay.d-mid { color: var(--n-y, #d4b75c); }
.qn-sheet .qn-delay.d-slow { color: var(--n-o, #e67f3c); }
.qn-sheet .qn-delay.d-high { color: var(--n-red, #f56c6c); }
.qn-sheet .qn-delay.d-timeout,
.qn-sheet .qn-delay.d-none { color: var(--n-r, #888888); }
.qn-sheet .qn-delay.d-testing { color: var(--focus-color); }

.qn-check {
  color: var(--focus-color);
  font-weight: 900;
  font-size: 1.05em;
}

.qn-empty {
  padding: 28px 10px;
  text-align: center;
  font-size: 0.9em;
  opacity: 0.7;
}

.qn-sheet-enter-active,
.qn-sheet-leave-active {
  transition: opacity 0.22s ease;
}

.qn-sheet-enter-active .qn-sheet,
.qn-sheet-leave-active .qn-sheet {
  transition: transform 0.24s cubic-bezier(0.22, 1, 0.36, 1);
}

.qn-sheet-enter-from,
.qn-sheet-leave-to {
  opacity: 0;
}

.qn-sheet-enter-from .qn-sheet,
.qn-sheet-leave-to .qn-sheet {
  transform: translateY(100%);
}
</style>
