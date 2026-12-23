import { ref, reactive } from 'vue'
import pfetch from 'pfetch'
import dayjs from 'dayjs'

let socket = void 0
let socketState = false
const connections = ref(0)
const connectionsObj = reactive({})
const mem = ref(0)
let lastUp = 0
let lastDown = 0
const upDiff = ref(0)
const downDiff = ref(0)

const msgAction = msg => {
  const end = dayjs().format( 'YYYY-MM-DDTHH:mm:ss.SSSZ' )
  const { data: raw } = msg
  const data = JSON.parse( raw )
  const { connections: connectionsArr, memory } = data
  mem.value = memory
  let upload = 0
  let download = 0
  if ( document.visibilityState === 'visible' ) connections.value = 0
  for ( const id of Object.keys( connectionsObj ) ) connectionsObj[ id ].alive = false
  for ( const c of connectionsArr ) {
    const { id, upload, download, chains, rule, start,
      metadata: { network: net, processPath, type: inbound,
        destinationIP: dIP, destinationPort: dPort, host, sourceIP: sIP, sourcePort: sPort
    }} = c
    if ( document.visibilityState === 'visible' ) connections.value ++
    if ( id in connectionsObj ) {
      connectionsObj[ id ].alive = true
      connectionsObj[ id ].upload = upload
      connectionsObj[ id ].download = download
      connectionsObj[ id ].end = end
    } else {
      let process = processPath
      if ( processPath.indexOf( '/' ) > -1 ) {
        process = processPath.split( '/' ).at( -1 )
      } else if ( processPath.indexOf( '\\' ) > -1 ) {
        process = processPath.split( '\\' ).at( -1 )
      }
      connectionsObj[ id ] = {
        alive: true,
        start, end,
        upload, download,
        net, process, host, dIP, dPort, sIP, sPort, inbound, chains, rule
      }
    }
  }
  for ( const id of Object.keys( connectionsObj ) ) {
    upload += connectionsObj[ id ].upload
    download += connectionsObj[ id ].download
  }
  if ( document.visibilityState === 'visible' ) upDiff.value = upload - lastUp
  if ( document.visibilityState === 'visible' ) downDiff.value = download - lastDown
  lastUp = upload
  lastDown = download
}

const startWS = async ( port, secret, tls, sni ) => {
  if ( socketState ) throw( 'Socket is already existed!' )
  socketState = true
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
        const interval = setInterval( () => {
          nfetch.get().then(() => {
            clearInterval( interval )
            r()
          })
        }, 500)
      }
    )
  })
  socket = new WebSocket( `${wsScheme}://${host}:${port}/connections?token=${secret}` )
  await new Promise( r => {
    const action = () => {
      socket.removeEventListener( 'open', action )
      r()
    }
    socket.addEventListener( 'open', action )
  })
  socket.addEventListener( 'message', msgAction )
}

const stopWS = async () => {
  if ( socketState ) {
    const lastSocket = socket
    lastSocket.removeEventListener( 'message', msgAction )
    lastSocket.close()
    socket = void 0
    socketState = false
    mem.value = 0
    connections.value = 0
    for ( const key of Object.keys( connectionsObj ) ) delete connectionsObj[ key ]
    upDiff.value = 0
    downDiff.value = 0
    lastUp = 0
    lastDown = 0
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
