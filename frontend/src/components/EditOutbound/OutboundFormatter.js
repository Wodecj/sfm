import { tempOutbound, statuses } from './OutboundInfo.js'

const formatProvider = async outbound => {
  try {
    const { outbounds, providers, includes, excludes, types, ports } = tempOutbound
    const { useAll } = statuses
    if ( outbounds.length > 0 ) {
      outbound.outbounds = []
      for ( const o of outbounds ) { outbound.outbounds.push( o ) }
    }
    if ( useAll ) {
      outbound.providers = 'all'
    } else {
      outbound.providers = []
      for ( const p of providers ) { outbound.providers.push( p ) }
    }
    if ( !useAll && providers.length === 0 ) return
    if ( includes.length > 0 ) {
      outbound.includes = []
      for ( const item of includes ) { outbound.includes.push( item ) }
    }
    if ( excludes !== '' ) outbound.excludes = excludes
    if ( types.length > 0 ) {
      outbound.types = []
      for ( const t of types ) { outbound.types.push( t ) }
    }
    if ( ports.length > 0 ) {
      const reg1 = /^\d+$/
      const reg2 = /^(\d+)?:(\d+)?$/
      for ( const port of ports ) {
        if ( ! reg1.test( port ) ) {
          if ( ! reg2.test( port ) ) throw( '出站端口筛选内容不合法' )
          if ( port === ':' ) throw( '出站端口筛选内容不合法' )
          const [ _, start = '0', end = '65535' ] = reg2.exec( port )
          const startPort = parseInt( start, 10 )
          const endPort = parseInt( end, 10 )
          if ( startPort < 0 ) throw( '出站端口筛选内容不合法' )
          if ( endPort > 65535 ) throw( '出站端口筛选内容不合法' )
          if ( startPort > endPort ) throw( '出站端口筛选内容不合法' )
        }
      }
      outbound.ports = ports
    }
  }
  catch( e ) {
    throw( e )
  }
}

const parseTime = ( time, timeStr ) => {
  const reg = /^(\d+[Hh])?(\d+[Mm])?(\d+[Ss])?(\d+(MS|ms))?(\d+(NS|ns))?$/
  const [ _, h = '0', m = '0', s = '0', ms = '0', ns = '0' ] = reg.exec( timeStr )
  time.h = parseInt( h, 10 )
  time.m = parseInt( m, 10 )
  time.s = parseInt( s, 10 )
  time.ms = parseInt( ms, 10 )
  time.ns = parseInt( ns, 10 )
  if ( time.ns > 1000 ) {
    const ms = Math.floor( time.ns / 1000 )
    time.ns -= 1000 * ms
    time.ms += ms
  }
  if ( time.ms > 1000 ) {
    const s = Math.floor( time.ms / 1000 )
    time.ms -= 1000 * s
    time.s += s
  }
  if ( time.s > 60 ) {
    const m = Math.floor( time.s / 60 )
    time.s -= 60 * m
    time.m += m
  }
  if ( time.m > 60 ) {
    const h = Math.floor( time.m / 60 )
    time.m -= 60 * h
    time.h += h
  }
}

const getRealTime = time => {
  return time.ns + time.ms * 1000 + time.s * 1000 * 1000 + time.m * 1000 * 1000 * 60 + time.h * 1000 * 1000 * 60 * 60
}

const formatUrltest = async outbound => {
  try {
    const { url, interval, tolerance, idle } = tempOutbound
    if ( url !== '' ) {
      try {
        new URL( url )
      }
      catch( e ) {
        throw( `出站测试地址不合法，原因是：${e}` )
      }
      outbound.url = url
    }
    const inter = { h: 0, m: 3, s: 0, ms: 0, ns: 0 }
    if ( interval !== '' ) {
      const reg = /^(\d+[Hh])?(\d+[Mm])?(\d+[Ss])?(\d+(MS|ms))?(\d+(NS|ns))?$/
      if ( ! reg.test( interval ) ) throw( '出站测试间隔内容不合法' )
      parseTime( inter, interval )
      if ( getRealTime( inter ) !== 0 ) outbound.interval = interval
    }
    if ( tolerance !== '' ) outbound.tolerance = tolerance
    const idl = { h: 0, m: 30, s: 0, ms: 0, ns: 0 }
    if ( idle !== '' ) {
      const reg = /^(\d+[Hh])?(\d+[Mm])?(\d+[Ss])?(\d+(MS|ms))?(\d+(NS|ns))?$/
      if ( ! reg.test( idle ) ) throw( '出站空闲超时内容不合法' )
      parseTime( idl, idle )
      if ( getRealTime( idl ) !== 0 ) outbound.idle_timeout = idle
    }
    if ( getRealTime( inter ) > getRealTime( idl ) ) throw( '出站测试间隔必须不大于出站空闲超时' )
  }
  catch( e ) {
    throw( e )
  }
}

const formatOutbound = async () => {
  try {
    const { tag, type, enabled, interrupt } = tempOutbound
    if ( tag === '' ) throw( '缺少出站名称' )
    if (
      tag.indexOf( '#' ) > -1 ||
      tag.indexOf( '/' ) > -1 ||
      tag.indexOf( '?' ) > -1
    ) throw( '出站名称不合法' )
    if ( type === '' ) throw( '缺少出站类型' )
    const outbound = { tag, type }
    if ( !enabled ) outbound.enabled = false
    if ( interrupt ) outbound.interrupt_exist_connections = true
    switch ( type ) {
      case 'selector': {
        const { defaultOut, fallbackd } = tempOutbound
        if ( defaultOut !== '' ) outbound.default = defaultOut
        if ( fallbackd ) outbound.fallback_by_delay_test = true
        await formatProvider( outbound )
        break
      }
      case 'urltest': {
        await formatUrltest( outbound )
        await formatProvider( outbound )
        break
      }
      default:
        throw( '不支持的出站类型' )
    }
    return outbound
  }
  catch( e ) {
    throw( e )
  }
}

export { formatOutbound }