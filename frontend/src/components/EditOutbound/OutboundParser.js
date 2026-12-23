import { tempOutbound, statuses, outboundTag } from './OutboundInfo.js'

const parseUrltest = async outbound => {
  const { url = '', interval = '', tolerance = 0, idle_timeout: idle = '' } = outbound
  if ( url !== '' ) tempOutbound.url = url
  if ( interval !== '' ) tempOutbound.interval = interval
  if ( tolerance !== 0 ) tempOutbound.tolerance = tolerance
  if ( idle !== '' ) tempOutbound.idle = idle
}

const parseProvider = async outbound => {  
  const { outbounds, providers, includes, excludes, types, ports } = outbound
  if ( outbounds !== void 0 ) for ( const o of outbounds ) { tempOutbound.outbounds.push( o ) }
  if ( providers !== void 0 ) {
    if ( providers === 'all' ) {
      statuses.useAll = true
    } else {
      for ( const p of providers ) { tempOutbound.providers.push( p ) }
    }
  }
  if ( includes !== void 0 ) if ( Array.isArray( includes ) ) {
    for ( const item of includes ) tempOutbound.includes.push( item )
  } else if ( typeof includes === 'string' ) tempOutbound.includes.push( includes )
  if ( excludes !== void 0 ) tempOutbound.excludes = excludes
  if ( types !== void 0 ) for ( const t of types ) { tempOutbound.types.push( t ) }
  if ( ports !== void 0 ) if ( Array.isArray( ports ) ) {
    for ( const item of ports ) tempOutbound.ports.push( item )
  } else if ( typeof ports === 'string' && ports !== '' ) tempOutbound.ports.push( ports )
}

const parseOutbound = async outbound => {
  const { tag = '', type = '', enabled = true, interrupt_exist_connections: interrupt = false, ...o } = outbound
  outboundTag.value = tag
  tempOutbound.tag = tag
  tempOutbound.type = type
  tempOutbound.enabled = enabled
  tempOutbound.interrupt = interrupt
  switch ( outbound.type ) {
    case 'selector': {
      const { default: defaultOut = '', fallback_by_delay_test: fallbackd = false } = o
      tempOutbound.defaultOut = defaultOut
      tempOutbound.fallbackd = fallbackd
      await parseProvider( o )
      break
    }
    case 'urltest': {
      await parseProvider( o )
      await parseUrltest( o )
      break
    }
  }
}

export { parseOutbound }