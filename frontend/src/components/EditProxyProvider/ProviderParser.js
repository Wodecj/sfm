import { tempProvider, statuses, providerName } from './ProviderInfo.js'

const parseProvider = async ( provider = {} ) => {
  const { enabled = true, name = '', type = '', enable_healthcheck = false, healthcheck_url = '', healthcheck_interval = '', extra = '', notice = '', ...p } = provider
  tempProvider.enabled = enabled
  providerName.value = name
  tempProvider.name = name
  tempProvider.type = type
  tempProvider.enable_healthcheck = enable_healthcheck
  tempProvider.healthcheck_url = healthcheck_url
  tempProvider.healthcheck_interval = healthcheck_interval
  switch( type ) {
    case 'remote': {
      parseHTTPProvider( { ...p, extra } )
      break
    }
    case 'local': {
      if ( extra !== void 0 ) parseExtraConfig( extra )
      break
    }
  }
  tempProvider.notice = notice
}

const parseHTTPProvider = ( provider = {} ) => {
  const { subLink, userAgent, timeout, interval, subInfo, extra } = provider
  tempProvider.subLink = subLink
  if ( userAgent !== void 0 ) {
    statuses.userAgent = true
    tempProvider.userAgent = userAgent
  }
  if ( timeout !== void 0 ) {
    statuses.timeout = true
    tempProvider.timeout = timeout
  }
  tempProvider.interval = interval
  tempProvider.subInfo = subInfo.check
  parseExtraConfig( extra )
}

const parseExtraConfig = ( extra = {} ) => {
  const { prefix, suffix, host, path, maxEarlyData, xray, sni, trans, insecure, dta, killHuoXing, uot, alterId, xudp, tfo, storeLastIP, strategy, detour } = extra
  if ( prefix !== void 0 ) {
    statuses.extra.prefix = true
    tempProvider.extra.prefix = prefix
  }
  if ( suffix !== void 0 ) {
    statuses.extra.suffix = true
    tempProvider.extra.suffix = suffix
  }
  if ( host !== void 0 ) {
    statuses.extra.host = true
    tempProvider.extra.host = host
  }
  if ( path !== void 0 ) {
    statuses.extra.path = true
    tempProvider.extra.path = path
  }
  if ( maxEarlyData !== void 0 ) {
    statuses.extra.maxEarlyData = true
    tempProvider.extra.maxEarlyData = maxEarlyData
  } else {
    statuses.extra.maxEarlyData = false
  }
  if ( xray === true ) tempProvider.extra.xray = true
  if ( sni !== void 0 ) {
    statuses.extra.sni = true
    tempProvider.extra.sni = sni
  }
  if ( trans !== void 0 ) tempProvider.extra.trans = trans
  if ( insecure === true ) tempProvider.extra.insecure = true
  if ( dta === true ) tempProvider.extra.dta = true
  if ( killHuoXing === true ) tempProvider.extra.killHuoXing = true
  if ( uot === true ) tempProvider.extra.uot = true
  if ( alterId !== void 0 ) {
    statuses.extra.alterId = true
    tempProvider.extra.alterId = alterId
  }
  if ( xudp === true ) tempProvider.extra.xudp = true
  if ( tfo !== void 0 ) tempProvider.extra.tfo = tfo
  if ( storeLastIP !== void 0 ) tempProvider.extra.storeLastIP = storeLastIP
  if ( strategy !== void 0 ) tempProvider.extra.strategy = strategy
  if ( detour !== void 0 ) tempProvider.extra.detour = detour
}

export { parseProvider }