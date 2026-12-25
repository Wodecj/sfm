import { ref, reactive } from 'vue'
import pfetch from 'pfetch'
import dayjs from 'dayjs'

let socket = void 0
let socketState = false
let retryTimer = void 0
let connectSession = 0
const connections = ref(0)
const connectionsObj = reactive({})
const mem = ref(0)
let lastUp = 0
let lastDown = 0
const upDiff = ref(0)
const downDiff = ref(0)

const msgAction = msg => {
  const end = dayjs().format( 'YYYY-MM-DDTHH:mm:ss.SSSZ' )
  let data
  try {
    data = JSON.parse( msg.data )
  } catch {
    return
  }
  const connectionsArr = Array.isArray( data?.connections ) ? data.connections : []
  mem.value = Number( data?.memory ) || 0
  let upload = 0
  let download = 0
  if ( document.visibilityState === 'visible' ) connections.value = 0
  for ( const id of Object.keys( connectionsObj ) ) connectionsObj[ id ].alive = false
  for ( const c of connectionsArr ) {
    if ( ! c || ! c.id ) continue
    const meta = c.metadata || {}
    const {
      id, upload: cUp = 0, download: cDown = 0, chains = [], rule = '', start = '',
    } = c
    const {
      network: net = '', processPath = '', type: inbound = '',
      destinationIP: dIP = '', destinationPort: dPort = '', host = '', sourceIP: sIP = '', sourcePort: sPort = '',
    } = meta
    if ( document.visibilityState === 'visible' ) connections.value ++
    if ( id in connectionsObj ) {
      connectionsObj[ id ].alive = true
      connectionsObj[ id ].upload = cUp
      connectionsObj[ id ].download = cDown
      connectionsObj[ id ].end = end
    } else {
      let process = String( processPath || '' )
      if ( process.indexOf( '/' ) > -1 ) {
        process = process.split( '/' ).at( -1 )
      } else if ( process.indexOf( '\\' ) > -1 ) {
        process = process.split( '\\' ).at( -1 )
      }
      connectionsObj[ id ] = {
        alive: true,
        start, end,
        upload: cUp, download: cDown,
        net, process, host, dIP, dPort, sIP, sPort, inbound, chains, rule
      }
    }
  }
  // Drop closed connections immediately to prevent unbounded memory growth
  for ( const id of Object.keys( connectionsObj ) ) {
    if ( ! connectionsObj[ id ].alive ) {
      delete connectionsObj[ id ]
      continue
    }
    upload += connectionsObj[ id ].upload
    download += connectionsObj[ id ].download
  }
  if ( document.visibilityState === 'visible' ) {
    upDiff.value = Math.max( 0, upload - lastUp )
    downDiff.value = Math.max( 0, download - lastDown )
  }
  lastUp = upload
  lastDown = download
}

const resetState = () => {
  if ( retryTimer !== void 0 ) {
    clearInterval( retryTimer )
    retryTimer = void 0
  }
  if ( socket ) {
    socket.removeEventListener( 'message', msgAction )
    try { socket.close() } catch {}
    socket = void 0
  }
  socketState = false
  mem.value = 0
  connections.value = 0
  for ( const key of Object.keys( connectionsObj ) ) delete connectionsObj[ key ]
  upDiff.value = 0
  downDiff.value = 0
  lastUp = 0
  lastDown = 0
}

const startWS = async ( port, secret, tls, sni ) => {
  if ( socketState ) throw( 'Socket is already existed!' )
  socketState = true
  const mySession = ++connectSession
  let scheme = 'http'
  let wsScheme = 'ws'
  let host = location.hostname
  if ( tls === true ) {
    scheme = 'https'
    wsScheme = 'wss'
    if ( sni !== '' ) host = sni
  }
  await new Promise( r => {
    const nfetch = new pfetch( { baseUrl: `${scheme}://${host}:${port}/`, headers: { authorization: `Bearer ${secret}` } } )
    nfetch.get().then(
      r,
      () => {
        if ( mySession !== connectSession ) return r()
        retryTimer = setInterval( () => {
          if ( mySession !== connectSession ) {
            clearInterval( retryTimer )
            retryTimer = void 0
            return r()
          }
          nfetch.get().then( () => {
            clearInterval( retryTimer )
            retryTimer = void 0
            r()
          }, () => {} )
        }, 500 )
      }
    )
  } )
  if ( mySession !== connectSession ) return
  const ws = new WebSocket( `${wsScheme}://${host}:${port}/connections?token=${encodeURIComponent( secret || '' )}` )
  socket = ws
  await new Promise( ( resolve, reject ) => {
    const cleanup = () => {
      ws.removeEventListener( 'open', onOpen )
      ws.removeEventListener( 'error', onError )
      ws.removeEventListener( 'close', onClose )
    }
    const onOpen = () => { cleanup(); resolve() }
    const onError = () => {
      cleanup()
      if ( mySession === connectSession ) resetState()
      reject( 'WebSocket connection failed' )
    }
    const onClose = () => {
      cleanup()
      if ( mySession === connectSession ) resetState()
      resolve()
    }
    ws.addEventListener( 'open', onOpen )
    ws.addEventListener( 'error', onError )
    ws.addEventListener( 'close', onClose )
  } )
  if ( mySession !== connectSession || socket !== ws ) return
  ws.addEventListener( 'message', msgAction )
  ws.addEventListener( 'close', () => {
    if ( mySession === connectSession && socket === ws ) resetState()
  } )
}

const stopWS = async () => {
  if ( socketState ) {
    connectSession++
    resetState()
  } else {
    throw( 'Socket is already closed!' )
  }
}

export {
  socketState,
  connections,
  connectionsObj,
  mem,
  upDiff,
  downDiff,
  startWS,
  stopWS
}
