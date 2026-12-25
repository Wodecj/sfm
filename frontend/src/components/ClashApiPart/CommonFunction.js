import { reactive, watch } from 'vue'
import pfetch from 'pfetch'

import { connectionsObj } from '../ClashWS.js'

let nfetch = void 0
let proxyGroups = void 0
let proxiesObject = void 0
let providersObject = void 0
let nodeTestSettings = void 0
let unwatch = void 0
let displaySettings = void 0
let promiseArr = void 0
let clashMode = void 0
const initialStatus = { status: true }
const testCache = { groups: [], proxies: [], providers: [] }

const initialization = () => {
  initialStatus.status = true
  clashMode = reactive({ mode: 'Rule', modes: [ 'Rule', 'Global', 'Direct' ] })
  proxyGroups = reactive([])
  proxiesObject = reactive({})
  providersObject = reactive({})
  displaySettings = reactive({ status: false, group: '' })
  nodeTestSettings = reactive({
    groups: {},
    providers: {},
    testUrl: 'https://www.gstatic.com/generate_204',
    directTestUrl: 'https://connectivitycheck.platform.hicloud.com/generate_204',
    orderBy: 'delay-up',
    hideNoDelay: false,
    marquee: true,
    maxLength: 20
  })
  const nodeTestSettingsRaw = window.localStorage.getItem( 'nodeTestSettings' )
  if ( nodeTestSettingsRaw !== null ) {
    const tempSettings = JSON.parse( nodeTestSettingsRaw )
    for ( const k of Object.keys( tempSettings ) ) nodeTestSettings[ k ] = tempSettings[ k ]
    if ( nodeTestSettings.maxLength < 1 ) nodeTestSettings.maxLength = 20
  }
  window.localStorage.setItem( 'nodeTestSettings', JSON.stringify( nodeTestSettings ) )
  unwatch = watch(
    nodeTestSettings,
    () => {
      window.localStorage.setItem( 'nodeTestSettings', JSON.stringify( nodeTestSettings ) )
  })
  promiseArr = new Array( nodeTestSettings.maxLength ).fill( { status: 'fulfilled' } )
}

const clearUpReactives = () => {
  unwatch()
  clashMode = void 0
  proxyGroups = void 0
  proxiesObject = void 0
  providersObject = void 0
  nodeTestSettings = void 0
  displaySettings = void 0
  unwatch = void 0
  ruleArr.length = 0
}

/**
 * 
 * @param { String | URL } url 
 * @param { String | URL } [base] 
 * @returns { Promise<URL> }
 */
const newURLAsync = async ( url, base ) => new URL( url, base )

const startSetting = group => {
  displaySettings.status = true
  if ( group !== void 0 ) {
    displaySettings.group = group
  } else {
    displaySettings.group = ''
  }
}

const stopSetting = () => {
  displaySettings.status = false
  displaySettings.group = ''
}

const deleteAllConnections = async () => {
  if ( ! nfetch ) return
  return nfetch.delete( '/connections' )
}

const setBaseUrlandAuthorization = async ( baseUrl, auth ) => { nfetch = new pfetch( { baseUrl, headers: { authorization: `Bearer ${auth}` } } ) }

const parseProxiesAndProviders = proxies => {
  const { outbounds, providers } = proxies
  for ( const k of Object.keys( outbounds ) ) {
    const { type, ...proxy } = outbounds[ k ]
    if ( type === 'selector' || type === 'urltest' ) {
      const { outbounds: outs } = proxy
      let now = ''
      if ( outs.length > 0 ) now = outs[ 0 ]
      proxiesObject[ k ] = { type, ...proxy, delay: 0, now, testing: false, thisWatch: () => {} }
      proxyGroups.push( k )
    } else {
      proxiesObject[ k ] = { type, ...proxy, delay: 0 }
    }
  }
  for ( const k of Object.keys( proxiesObject ) ) {
    const { type, now } = proxiesObject[ k ]
    if ( ( type === 'selector' || type === 'urltest' ) && now !== '' ) {
      proxiesObject[ k ].thisWatch = watch(
        () => proxiesObject[ now ].delay,
        () => { proxiesObject[ k ].delay = proxiesObject[ now ].delay }
      )
    }
  }
  for ( const tag of providers ) providersObject[ tag ] = { testing: false, outbounds: [] }
}

const setClashModeList = list => {
  clashMode.modes.length = 0
  for ( const mode of list ) clashMode.modes.push( mode )
}

const checkCircle = ( group, name ) => {
  let result = true
  let testObj = proxiesObject[ name ]
  while ( new Set([ 'selector', 'urltest' ]).has( testObj.type ) ) {
    if ( testObj.now === group ) {
      result = false
      break
    }
    testObj = proxiesObject[ testObj.now ]
  }
  return result
}

const getCurrentClashMode = () => nfetch.get( '/configs', { responseType: 'json' } )
.then( ({ data: { mode = 'Rule', modes = [ 'Rule', 'Global', 'Direct' ] } }) => {
  setClashModeList( modes )
  clashMode.mode = mode
} )

const changeClashMode = async () => {
  const { mode } = clashMode
  return nfetch.patch( '/configs', { mode } ).then( () => { deleteAllConnections() }, () => void 0 ).then( getCurrentClashMode )
}

const refreshDelay = async () => {
  const { data: { proxies } } = await nfetch.get( '/proxies', { responseType: 'json' } ).catch(({ message }) => { throw message } )
  for ( const k of Object.keys( proxies ).filter( k => proxiesObject[ k ] === void 0 ) ) proxiesObject[ k ] = { type: proxies[ k ].type.toLowerCase(), delay: 0 }
  for ( const k of Object.keys( proxiesObject ).filter( k => proxies[ k ] === void 0 ) ) delete proxiesObject[ k ]
  for ( const proxy of Object.values( proxiesObject ) ) {
    const { type, delay } = proxy
    if ( type !== 'selector' && type !== 'urltest' ) if ( delay !== 0 ) {
      proxy.delay = -1
    } else if ( initialStatus.status ) proxy.delay = -1
  }
  for ( const k of Object.keys( proxiesObject ) ) {
    const { type } = proxiesObject[ k ]
    if ( type === 'selector' || type === 'urltest' ) {
      const { now, all } = proxies[ k ]
      proxiesObject[ k ].outbounds = all
      if ( proxiesObject[ k ].now !== now ) {
        proxiesObject[ k ].now = now
        proxiesObject[ k ].thisWatch()
        proxiesObject[ k ].thisWatch = watch(
          () => proxiesObject[ now ].delay,
          () => { proxiesObject[ k ].delay = proxiesObject[ now ].delay }
        )
      }
    } else if (
      proxies[ k ].history !== void 0 &&
      Array.isArray( proxies[ k ].history ) &&
      proxies[ k ].history.length > 0
    ) proxiesObject[ k ].delay = proxies[ k ].history.at( -1 ).delay
  }
  const { data: { providers } } = await nfetch.get( '/providers/proxies', { responseType: 'json' } )
  for ( const tag of Object.keys( providers ) ) {
    const { proxies = [] } = providers[ tag ]
    providersObject[ tag ].outbounds = proxies.map( p => p.name )
  }
}

const recordQuickRecent = ( group, name ) => {
  try {
    const raw = window.localStorage.getItem( 'sfm.quickNodes.v1' )
    const obj = raw ? JSON.parse( raw ) : { group: '', sortBy: 'delay', recent: {} }
    if ( ! obj.recent || typeof obj.recent !== 'object' ) obj.recent = {}
    const cur = Array.isArray( obj.recent[ group ] ) ? obj.recent[ group ] : []
    obj.recent[ group ] = [ name, ...cur.filter( n => n !== name ) ].slice( 0, 10 )
    window.localStorage.setItem( 'sfm.quickNodes.v1', JSON.stringify( obj ) )
    window.dispatchEvent( new Event( 'sfm-recent-node' ) )
  } catch {
    // ignore storage errors
  }
}

const changeSeleted = async ( group, name ) => {
  if ( ! checkCircle( group, name ) ) throw( '这样会导致回环，不允许选择' )
  proxiesObject[ group ].now = name
  proxiesObject[ group ].delay = proxiesObject[ name ].delay
  proxiesObject[ group ].thisWatch()
  proxiesObject[ group ].thisWatch = watch(
    () => proxiesObject[ name ].delay,
    () => { proxiesObject[ group ].delay = proxiesObject[ name ].delay }
  )
  for ( const id of Object.keys( connectionsObj ) ) {
    const { chains, alive } = connectionsObj[ id ]
    if ( alive && chains.indexOf( group ) > -1 ) nfetch.delete( `/connections/${id}` ).catch( e => e )
  }
  return nfetch.put( `/proxies/${encodeURIComponent( group )}`, { name } ).then( () => {
    recordQuickRecent( group, name )
    return refreshDelay()
  }, ({ message }) => alert( message ) )
}

const testItem = async ( item, url ) => {
  let testUrl = url
  if ( proxiesObject[ item ].type === 'direct' ) {
    if ( nodeTestSettings.directTestUrl === '' ) nodeTestSettings.directTestUrl = 'https://connectivitycheck.platform.hicloud.com/generate_204'
    await newURLAsync( nodeTestSettings.directTestUrl ).catch( () => { nodeTestSettings.directTestUrl = 'https://connectivitycheck.platform.hicloud.com/generate_204' } )
    testUrl = nodeTestSettings.directTestUrl
  }
  return nfetch.get(
    `/proxies/${encodeURIComponent( item )}/delay?timeout=5000&url=${encodeURIComponent( testUrl )}`,
    { responseType: 'json' }
  ).then( ({ data: { delay } }) => { proxiesObject[ item ].delay = delay }, () => { proxiesObject[ item ].delay = -1 } )
}

/**
 * 
 * @param { Promise<any> } item
 * @param { Object[] }     PromiseAllArr
 * @param { Number }       i
 * @returns { Promise<void> }
 */
const promiseItem = async ( item, PromiseAllArr, i ) => {
  PromiseAllArr[ i ] = { status: 'pending' }
  return item.then( () => { PromiseAllArr[ i ] = { status: 'fulfilled' } }, error => { PromiseAllArr[ i ] = { status: 'rejected', error } } )
}

const getPromise = ( len, f ) => {
  let flag = 0
  return new Promise( res => {
    const doneArr = new Array( len ).fill( false )
    const interval = setInterval( () => {
      if ( flag < len ) {
        for ( let i = 0; i < nodeTestSettings.maxLength; i++ ) {
          const { status } = promiseArr[ i ]
          if ( status === 'fulfilled' ) {
            f( i, flag, doneArr )
            flag ++
            if ( flag >= len ) break
          }
        }
      } else {
        let doneFlag = true
        for ( let i = 0; i < flag; i++ ) {
          if ( ! doneArr[ i ] ) {
            doneFlag = false
            break
          }
        }
        if ( doneFlag ) {
          clearInterval( interval )
          res()
        }
      }
    }, 100 )
  })
}

const testGroup = async group => {
  const groupItem = proxiesObject[ group ]
  testCache.groups[ group ] = true
  groupItem.delay = 0
  groupItem.testing = true

  let testUrl = ''
  if ( nodeTestSettings.groups[ group ].testUrl === '' ) {
    if ( nodeTestSettings.testUrl === '' ) nodeTestSettings.testUrl = 'https://www.gstatic.com/generate_204'
    await newURLAsync( nodeTestSettings.testUrl ).catch( () => { nodeTestSettings.testUrl = 'https://www.gstatic.com/generate_204' } )
    testUrl = nodeTestSettings.testUrl
  } else {
    await newURLAsync( nodeTestSettings.groups[ group ].testUrl ).catch( () => { nodeTestSettings.groups[ group ].testUrl = 'https://www.gstatic.com/generate_204' } )
    testUrl = nodeTestSettings.groups[ group ].testUrl
  }

  if ( ! nodeTestSettings.marquee ) {
    for ( const p of groupItem.outbounds ) {
      proxiesObject[ p ].delay = 0
      testCache.proxies[ p ] = true
    }
    return nfetch.get(
      `/group/${encodeURIComponent( group )}/delay?timeout=5000&url=${encodeURIComponent( testUrl )}`,
      { responseType: 'json' } )
    .then( ({ data: delay }) => { for ( const p of groupItem.outbounds ) proxiesObject[ p ].delay = delay[ p ] || -1 }, () => void 0 )
    .then( () => {
      groupItem.testing = false
      for ( const p of groupItem.outbounds ) delete testCache.proxies[ p ]
      delete testCache.groups[ group ]
    } )
  }

  const promArr = []
  const proxyArr = []
  for ( const p of groupItem.outbounds.filter( p => ! ( ( p in testCache.groups ) || ( p in testCache.proxies ) ) ) ) {
    switch( proxiesObject[ p ].type ) {
      case 'dns':
      case 'block': continue
      case 'selector':
      case 'urltest': {
        promArr.push( testGroup( p ) )
        break
      }
      default: {
        proxyArr.push( p )
        proxiesObject[ p ].delay = 0
        testCache.proxies[ p ] = true
      }
    }
  }
  promArr.push( getPromise( proxyArr.length, ( i, flag, doneArr ) => {
    const item = proxyArr[ flag ]
    const prom = testItem( item, testUrl )
    const iflag = flag
    promiseItem( prom, promiseArr, i ).then( () => { doneArr[ iflag ] = true } )
  }))
  await Promise.all( promArr )
  groupItem.testing = false
  for ( const p of proxyArr ) delete testCache.proxies[ p ]
  delete testCache.groups[ group ]
}

const testProvider = async provider => {
  const providerItem = providersObject[ provider ]
  providerItem.testing = true

  if ( ! nodeTestSettings.marquee ) {
    for ( const p of providerItem.outbounds ) {
      proxiesObject[ p ].delay = 0
      testCache[ p ] = true
    }
    return nfetch.get(
      `/providers/proxies/${encodeURIComponent( provider )}/healthcheck`,
      { responseType: 'json' } )
    .then( ({ data: delay }) => { for ( const p of providerItem.outbounds ) proxiesObject[ p ].delay = delay[ p ] || -1 }, () => void 0 )
    .then( () => {
      providerItem.testing = false
      for ( const p of providerItem.outbounds ) delete testCache.proxies[ p ]
    } )
  }
  let testUrl = ''
  if ( nodeTestSettings.providers[ provider ].testUrl === '' ) {
    if ( nodeTestSettings.testUrl === '' ) nodeTestSettings.testUrl = 'https://www.gstatic.com/generate_204'
    await newURLAsync( nodeTestSettings.testUrl ).catch( () => { nodeTestSettings.testUrl = 'https://www.gstatic.com/generate_204' } )
    testUrl = nodeTestSettings.testUrl
  } else {
    await newURLAsync( nodeTestSettings.providers[ provider ].testUrl ).catch( () => { nodeTestSettings.providers[ provider ].testUrl = 'https://www.gstatic.com/generate_204' } )
    testUrl = nodeTestSettings.providers[ provider ].testUrl
  }
  const promArr = []
  const proxyArr = []
  for ( const p of providerItem.outbounds.filter( p => ! ( p in testCache.proxies ) ) ) {
    switch( proxiesObject[ p ].type ) {
      case 'dns':
      case 'block': continue
      default: {
        proxyArr.push( p )
        proxiesObject[ p ].delay = 0
        testCache[ p ] = true
      }
    }
  }
  promArr.push( getPromise( proxyArr.length, ( i, flag, doneArr ) => {
    const item = proxyArr[ flag ]
    const prom = testItem( item, testUrl )
    const iflag = flag
    promiseItem( prom, promiseArr, i ).then( () => { doneArr[ iflag ] = true } )
  }))
  await Promise.all( promArr )
  providerItem.testing = false
  for ( const p of proxyArr ) delete testCache.proxies[ p ]
}

const parsedType = type => {
  switch( type ) {
    case 'selector': return '手动选择'
    case 'urltest': return '自动选择'
    case 'fallback': return '故障转移'
    case 'loadbalance': return '负载均衡'
    case 'direct': return '直连'
    case 'block': return '阻断'
    case 'http': return 'HTTP'
    case 'naive': return 'Naive'
    case 'shadowsocks': return 'SS'
    case 'shadowsocksr': return 'SSR'
    case 'vmess': return 'VM'
    case 'vless': return 'VL'
    case 'trojan': return 'Trj'
    case 'wireguard': return 'WG'
    case 'tor': return 'Tor'
    case 'hysteria': return 'Hy'
    case 'hysteria2': return 'Hy2'
    case 'tuic': return 'TC'
  }
  return result
}

/**
 * @typedef ruleItem
 * @property { String }  uuid
 * @property { Boolean } enabled
 * @property { String }  type
 * @property { String }  payload
 * @property { String }  proxy
 */

/** @type { ruleItem[] } */
const ruleArr = []

/**
 * 
 * @returns { Promise<ruleItem[]> }
 */
const getRules = async () => {
  if ( ruleArr.length > 0 ) return ruleArr
  const { data: { rules } } = await nfetch.get( '/rules', { responseType: 'json' } )
  for ( const rule of rules ) ruleArr.push( { enabled: true, ...rule } )
  return ruleArr
}

/**
 * @typedef pfetchResponse
 * @property { Boolean }                ok
 * @property { Number }                 status
 * @property { String }                 statusText
 * @property { ReadableStream }         data
 * @property { Record<String, String> } headers
 * @property { String }                 filename
 * @property { Boolean }                redirected
 * @property { String }                 url
 * @property { ResponseType }           type
 * @property { Response }               response
 */

/** 
 * 
 * @param { String } uuid
 * @returns { Promise<pfetchResponse> }
 */
const changeRuleStatus = uuid => nfetch.put( `/rules/${uuid}` )

export {
  initialization,
  initialStatus,
  clearUpReactives,
  clashMode,
  proxyGroups,
  proxiesObject,
  providersObject,
  displaySettings,
  nodeTestSettings,
  startSetting,
  stopSetting,
  parsedType,
  changeClashMode,
  getCurrentClashMode,
  parseProxiesAndProviders,
  refreshDelay,
  changeSeleted,
  testGroup,
  testProvider,
  getRules,
  changeRuleStatus,
  setBaseUrlandAuthorization,
  deleteAllConnections
}