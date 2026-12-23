import { tempProvider, statuses } from './ProviderInfo.js'
import { testIPv4, testIPv6 } from '../IPChecker.js'

const testURL = async ( name = '', url = '' ) => {
  try {
    new URL( url )
  }
  catch( e ) {
    throw( `${name} 不合法，原因是：${e}` )
  }
}

const formatProvider = async () => {
  try {
    const provider = {}
    if ( tempProvider.enabled === false ) provider.enabled = false
    if ( tempProvider.name === '' ) throw( '请填写出站提供者名称' )
    if (
      tempProvider.name.indexOf( '#' ) > -1 ||
      tempProvider.name.indexOf( '/' ) > -1 ||
      tempProvider.name.indexOf( '?' ) > -1
    ) throw( '出站提供者名称不合法' )
    if ( ! ( new Set([ 'remote', 'local' ]).has( tempProvider.type ) ) ) throw( '出站提供者类型不合法' )
    provider.name = tempProvider.name
    provider.type = tempProvider.type
    if ( tempProvider.enable_healthcheck === true ) provider.enable_healthcheck = true
    if ( tempProvider.healthcheck_url !== '' ) {
      const url = tempProvider.healthcheck_url
      try {
        new URL( url )
      }
      catch( e ) {
        throw( `提供者内出站测试地址不合法` )
      }
      provider.healthcheck_url = url
    }
    if ( tempProvider.healthcheck_interval !== '' ) {
      const interval = tempProvider.healthcheck_interval
      const reg = /^(\d+[Hh])?(\d+[Mm])?(\d+[Ss])?$/
      if ( ! reg.test( interval ) ) throw( '提供者内出站测试间隔不合法' )
      provider.healthcheck_interval = interval
    }
    switch( tempProvider.type ) {
      case 'remote':
        await formatHTTPConfig( provider )
        break
      case 'local':
        await formatExtraConfig( provider, tempProvider.extra )
        break
      default:
        throw( 'Bad Type' )
    }
    if ( tempProvider.notice !== '' ) provider.notice = tempProvider.notice
    return provider
  }
  catch( e ) {
    throw( e )
  }
}

const formatExtraConfig = async ( provider = {}, extra = {} ) => {
  try {
    const reg = new RegExp( '^[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)+$' )
    provider.extra = {}
    if ( statuses.extra.prefix === true && extra.prefix !== '' ) provider.extra.prefix = extra.prefix
    if ( statuses.extra.suffix === true && extra.suffix !== '' ) provider.extra.suffix = extra.suffix
    if ( statuses.extra.host === true && extra.host !== '' ) {
      if ( testIPv4( extra.host ) || testIPv6( extra.host ) ) throw( '自定义 host 不合法' )
      if ( ! reg.test( extra.host ) ) throw( '自定义 host 不合法' )
      provider.extra.host = extra.host
    }
    if ( statuses.extra.path === true && extra.path !== '' ) {
      if ( extra.path[ 0 ] !== '/' ) throw( '自定义 path 不合法' )
      provider.extra.path = extra.path
    }
    if ( statuses.extra.maxEarlyData === true && extra.maxEarlyData !== '' ) {
      provider.extra.maxEarlyData = extra.maxEarlyData
    }
    if ( extra.xray === true ) provider.extra.xray = true
    if ( statuses.extra.sni === true && extra.sni !== '' ) {
      if ( testIPv4( extra.sni ) || testIPv6( extra.sni ) ) throw( '自定义 sni 不合法' )
      if ( ! reg.test( extra.sni ) ) throw( '自定义 sni 不合法' )
      provider.extra.sni = extra.sni
    }
    if ( extra.trans !== '' ) provider.extra.trans = extra.trans
    if ( extra.insecure === true ) provider.extra.insecure = true
    if ( extra.dta === true ) provider.extra.dta = true
    if ( extra.killHuoXing === true ) provider.extra.killHuoXing = true
    if ( extra.uot === true ) provider.extra.uot = true
    if ( statuses.extra.alterId === true && extra.alterId !== '' ) provider.extra.alterId = extra.alterId
    if ( extra.xudp === true ) provider.extra.xudp = true
    if ( extra.tfo !== '' ) provider.extra.tfo = extra.tfo
    if ( extra.storeLastIP !== '' ) provider.extra.storeLastIP = extra.storeLastIP
    if ( extra.strategy !== '' ) provider.extra.strategy = extra.strategy
    if ( extra.detour !== '' ) provider.extra.detour = extra.detour
    if ( Object.keys( provider.extra ).length === 0 ) delete provider.extra
  }
  catch( e ) {
    throw( e )
  }
}

const formatHTTPConfig = async ( provider = {} ) => {
  try {
    await testURL( 'subLink', tempProvider.subLink )
    provider.subLink = tempProvider.subLink
    if ( statuses.userAgent === true && tempProvider.userAgent !== '' ) provider.userAgent = tempProvider.userAgent
    if ( statuses.timeout === true && tempProvider.timeout !== '' ) provider.timeout = tempProvider.timeout
    if ( tempProvider.interval === '' ) tempProvider.interval = 3600 
    if ( tempProvider.interval > 0 && tempProvider.interval < 3600 ) throw( '订阅拉取必须大于 3600 或置 0' )
    provider.interval = tempProvider.interval
    provider.subInfo = { timeStamp: 0 }
    provider.subInfo.check = tempProvider.subInfo
    provider.timeStamp = 0
    await formatExtraConfig( provider, tempProvider.extra )
  }
  catch( e ) {
    throw( e )
  }
}

export { formatProvider }