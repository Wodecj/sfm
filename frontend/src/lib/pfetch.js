// @ts-check

const runningEnv = (() => {
  if ( typeof window === 'object' ) {
    return true
  } else if ( Object.prototype.toString.call( process ) === '[object process]' ) {
    return false
  }
  throw 'Unknow runtime'
})()

/**
 * 
 * @param { Number } runtime 
 * @returns { Promise<void> }
 */
const delay = runtime => new Promise( r => setTimeout( r, runtime ) )

const parseResponseBody = async ( response, responseType = '', contentType = '', empty ) => {
  switch( responseType ) {
    case 'text' :
      if ( empty ) return ''
      return response.text()
    case 'json' :
      if ( empty ) return {}
      return response.json()
    case 'form' :
      if ( empty ) return new FormData
      return response.formData()
    case 'blob' :
      if ( empty ) return new Blob
      return response.blob()
    case 'buffer' :
      if ( empty ) return new ArrayBuffer( 0 )
      return response.arrayBuffer()
    case 'stream':
      if ( empty ) return new ReadableStream
      break
    case '':
      if ( contentType.includes( 'text' ) ) {
        if ( empty ) return ''
        return response.text()
      } else if ( contentType.includes( 'json' ) ) {
        if ( empty ) return {}
        return response.json()
      } else if ( contentType.includes( 'form-data' ) ) {
        if ( empty ) return new FormData
        return response.formData()
      } else if ( contentType.includes( 'octet-stream' ) ) {
        if ( empty ) return new Blob
        return response.blob()
      }
      break
    default:
      throw `Unknown reseponse type: ${responseType}`
  }
  return response.body
}

/**
 * @param { String }    file
 * @returns { String }
 */
const getLegalFileName = file => {
  let result = file.trim()
  while ( result.includes( '  ' ) ) result = result.replaceAll( '  ', ' ' )
  while ( /^(.*?)"(.*)"(.*?)$/.test( result ) ) {
    // @ts-ignore
    const [ _, prefix, middle, suffix ] = /^(.*?)"(.*)"(.*?)$/.exec( result )
    result = `${prefix}“${middle}”${suffix}`
  }
  const replaceObj = {
    '?': "？",
    '|': "｜",
    ':': "：",
    '*': "_",
    '\\': "",
    '/': "",
    '"': "'",
    '<<': "《",
    '<': "《",
    '>>': "》",
    '>': "》",
  }
  for ( const char of Object.keys( replaceObj ) ) {
    if ( result.indexOf( char ) === -1 ) continue
    const reg = new RegExp( `\\s*\\${char}\\s*`, 'g' )
    result = result.replaceAll( reg, replaceObj[ char ] )
  }
  return result.replaceAll( ' ', '_' )
}

const getFileName = ( url = '', contentDisposition = '' ) => {
  if ( contentDisposition !== '' ) {
    for ( const item of contentDisposition.split( ';' ).map( i => i.trim() ) ) {
      const result = /^filename=(.*)$/i.exec( item )
      if ( ! result ) continue
      let [ _, filename ] = result
      // @ts-ignore
      while ( /^"(.*)"$/.test( filename ) ) filename = /^"(.*)"$/.exec( filename )[ 1 ]
      return getLegalFileName( filename )
    }
  }
  // @ts-ignore
  return getLegalFileName( new URL( url ).pathname.split( '/' ).at( -1 ) )
}

const nfetch = async ( url = '', method, config, timeout = 3 ) => {
  const defaultRetry = ( method === 'GET' || method === 'HEAD' ) ? 3 : 0
  const { responseType, retry = defaultRetry, signal: externalSignal, ...rest } = config
  if ( typeof retry !== 'number' ) throw( `retry must be number` )
  const controller = new AbortController()
  let timedOut = false
  const timer = setTimeout( () => {
    timedOut = true
    controller.abort()
  }, timeout )
  const onExternalAbort = () => controller.abort()
  if ( externalSignal ) {
    if ( externalSignal.aborted ) controller.abort()
    else externalSignal.addEventListener( 'abort', onExternalAbort, { once: true } )
  }
  /**
   * A modern fetch container with AbortController timeout and safe retry
   * @param    { Number }  count  Record count retried
   * @returns  { Promise<Response> }
   */
  const fetchContainer = count => fetch( url, { ...rest, method, signal: controller.signal } )
  .catch( e => {
    if ( ! timedOut && ! controller.signal.aborted && count < retry ) return fetchContainer( count + 1 )
    if ( timedOut ) throw `${timeout / 1000}s timeout`
    if ( runningEnv ) throw e.message
    throw e.cause ? e.cause.message : e.message
  } )
  let response
  try {
    response = await fetchContainer( 0 )
  } catch ( message ) {
    throw { message }
  } finally {
    clearTimeout( timer )
    if ( externalSignal ) externalSignal.removeEventListener( 'abort', onExternalAbort )
  }
  const { ok, status, statusText, headers: headersRaw, redirected, url: reqUrl, type } = response
  const headers = {}
  headersRaw.forEach( ( v, k ) => { headers[ k.toLowerCase() ] = v.toLowerCase() } )
  const filename = getFileName( url, headers[ 'content-disposition' ] )
  const empty = method === 'HEAD' || [ 204, 304 ].includes( status ) || ( headers[ 'content-length' ] !== void 0 && parseInt( headers[ 'content-length' ], 10 ) === 0 )
  const data = await parseResponseBody( response.clone(), responseType, headers[ 'content-type' ], empty )
  const res = { ok, status, statusText, headers, redirected, url: reqUrl, type, filename, data, response }
  if ( ok ) return res
  const message = `Response ${status} ${statusText}`
  throw { ...res, message }
}

/**
 * 
 * @template T
 * @param    { Object | Array | String | T } data 
 * @param    { Object } headers 
 * @returns  { String | String | String | T }
 */

const parseBodyType = ( data, headers ) => {
  let body = data
  if ( typeof data === 'object' ) {
    const type = Object.prototype.toString.call( data )
    if ( type === '[object Object]' || type === '[object Array]' ) {
      headers[ 'content-type' ] = 'application/json; charset=utf-8'
      body = JSON.stringify( body )
    } else if ( type === '[object FormData]' ) headers[ 'content-type' ] = 'multipart/form-data; boundary=something'
  } else if ( typeof data === 'string' ) {
    try {
      JSON.parse( data )
      headers[ 'content-type' ] = 'application/json; charset=utf-8'
    }
    catch {
      headers[ 'content-type' ] = 'text/plain; charset=utf-8'
    }
  } else if ( typeof data === 'number' ) {
    headers[ 'content-type' ] = 'text/plain; charset=utf-8'
  }
  return body
}

const cleanUpUrl = url => {
  if ( url.endsWith( '/' ) ) return url.slice( 0, -1 )
  return url
}

const parseTimeout = ( timeout = 0, baseTimeout = 0 ) => {
  let realTimeout = 30
  if ( baseTimeout > 0 ) realTimeout = baseTimeout
  if ( timeout > 0 ) realTimeout = timeout
  return realTimeout
}

const parseUrl = ( url = '', baseUrl = '' ) => {
  if ( baseUrl !== '' )  return cleanUpUrl( new URL( url, baseUrl ).href )
  if ( runningEnv ) return new URL( url, window.location.origin ).href
  return new URL( url ).href
}

const nget = ( url = '', config = {}, baseHeaders = {}, baseTimeout = 0 ) => {
  const { timeout = 0, headers = {}, ...conf } = config
  return nfetch( url, 'GET', { headers: { ...baseHeaders, ...headers }, ...conf }, parseTimeout( timeout, baseTimeout ) * 1000 )
}

const nhead = ( url = '', config = {}, baseHeaders = {}, baseTimeout = 0 ) => {
  const { timeout = 0, headers = {}, ...conf } = config
  return nfetch( url, 'HEAD', { headers: { ...baseHeaders, ...headers }, ...conf }, parseTimeout( timeout, baseTimeout ) * 1000 )
}

const ndelete = ( url = '', config = {}, baseHeaders = {}, baseTimeout = 0 ) => {
  const { timeout = 0, headers = {}, ...conf } = config
  return nfetch( url, 'DELETE', { headers: { ...baseHeaders, ...headers }, ...conf }, parseTimeout( timeout, baseTimeout ) * 1000 )
}

const npost = ( url = '', data, config = {}, baseHeaders = {}, baseTimeout = 0 ) => {
  const { timeout = 0, headers = {}, ...conf } = config
  const body = parseBodyType( data, headers )
  return nfetch( url, 'POST', { body, headers: { ...baseHeaders, ...headers }, ...conf }, parseTimeout( timeout, baseTimeout ) * 1000 )
}

const nput = ( url = '', data, config = {}, baseHeaders = {}, baseTimeout = 0 ) => {
  const { timeout = 0, headers = {}, ...conf } = config
  const body = parseBodyType( data, headers )
  return nfetch( url, 'PUT', { body, headers: { ...baseHeaders, ...headers }, ...conf }, parseTimeout( timeout, baseTimeout ) * 1000 )
}

const noptions = ( url = '', data, config = {}, baseHeaders = {}, baseTimeout = 0 ) => {
  const { timeout = 0, headers = {}, ...conf } = config
  const body = parseBodyType( data, headers )
  return nfetch( url, 'OPTIONS', { body, headers: { ...baseHeaders, ...headers }, ...conf }, parseTimeout( timeout, baseTimeout ) * 1000 )
}

const npatch = ( url = '', data, config = {}, baseHeaders = {}, baseTimeout = 0 ) => {
  const { timeout = 0, headers = {}, ...conf } = config
  const body = parseBodyType( data, headers )
  return nfetch( url, 'PATCH', { body, headers: { ...baseHeaders, ...headers }, ...conf }, parseTimeout( timeout, baseTimeout ) * 1000 )
}

const pfetch = function ( options ) {
  if ( new.target !== void 0 ) {
    const { baseUrl: baseUrlRaw = '', headers = {}, timeout = 30 } = options
    if ( typeof baseUrlRaw !== 'string' ) throw 'baseUrl must be a string'
    if ( Object.prototype.toString.call( headers ) !== '[object Object]' ) throw 'headers must be a object'
    if ( typeof timeout !== 'number' ) throw 'timeout must be a number'
    const baseUrl = parseUrl( baseUrlRaw )
    const obj = {
      get: ( url = '', config = {} ) => nget( cleanUpUrl( parseUrl( url, baseUrl ) ), config, headers, timeout ),
      head: ( url = '', config = {} ) => nhead( cleanUpUrl( parseUrl( url, baseUrl ) ), config, headers, timeout ),
      delete: ( url = '', config = {} ) => ndelete( cleanUpUrl( parseUrl( url, baseUrl ) ), config, headers, timeout ),
      post: ( url = '', body, config = {} ) => npost( cleanUpUrl( parseUrl( url, baseUrl ) ), body, config, headers, timeout ),
      put: ( url = '', body, config = {} ) => nput( cleanUpUrl( parseUrl( url, baseUrl ) ), body, config, headers, timeout ),
      options: ( url = '', body, config = {} ) => noptions( cleanUpUrl( parseUrl( url, baseUrl ) ), body, config, headers, timeout ),
      patch: ( url = '', body, config = {} ) => npatch( cleanUpUrl( parseUrl( url, baseUrl ) ), body, config, headers, timeout ),
    }
    return obj
  }
  const { url, method = 'get', body, ...config } = options
  switch( method.toLowerCase() ) {
    case 'get': return nget( url, config )
    case 'head': return nhead( url, config )
    case 'delete': return ndelete( url, config )
    case 'post': return npost( url, body, config )
    case 'put': return nput( url, body, config )
    case 'options': return noptions( url, body, config )
    case 'patch': return npatch( url, body, config )
  }
  throw( 'Invalid method' )
}

pfetch.get = ( url = '', config = {} ) => nget( cleanUpUrl( parseUrl( url ) ), config )

pfetch.head = ( url = '', config = {} ) => nhead( cleanUpUrl( parseUrl( url ) ), config )

pfetch.delete = ( url = '', config = {} ) => ndelete( cleanUpUrl( parseUrl( url ) ), config )

pfetch.post = ( url = '', body, config = {} ) => npost( cleanUpUrl( parseUrl( url ) ), body, config )

pfetch.put = ( url = '', body, config = {} ) => nput( cleanUpUrl( parseUrl( url ) ), body, config )

pfetch.options = ( url = '', body, config = {} ) => noptions( cleanUpUrl( parseUrl( url ) ), body, config )

pfetch.patch = ( url = '', body, config = {} ) => npatch( cleanUpUrl( parseUrl( url ) ), body, config )

export default pfetch

export { getLegalFileName }