<script setup>
import { ref, reactive, watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import pfetch from 'pfetch'

import { CommonChecker } from './FetchErrorChecker.js'

import GridOutside from './CommonComponents/GridOutside.vue'
import TextButton from './CommonComponents/TextButton.vue'
import CheckboxVue from './CommonComponents/Checkbox.vue'
import BasicItem from './CommonComponents/BasicItem.vue'
import RadiosVue from './CommonComponents/Radios.vue'
import ButtonVue from './CommonComponents/Button.vue'

const nfetch = new pfetch( { baseUrl: '/api/' , headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const { push } = useRouter()
const platform = ref( false )
const tempConfig = reactive({
  apMode: {
    enabled: true,
    compatibilityMode: true,
  },
  startWithSingBox: true,
  bindHost: '127.0.0.1',
  authorizationKey: 'node',
  autoDownSub: true,
  autoDownGeo: {
    enabled: true
  },
  immediateProtect: false,
  ipv6: false,
  unifiedDelay: true,
  showSpeed: `${window.localStorage.getItem( 'showSpeed' )}` === 'true',
  showQuickNodes: window.localStorage.getItem( 'showQuickNodes' ) !== 'false'
})
const version = ref( '' )
const bindHostOpts = reactive( [ { title: '仅本机', value: '127.0.0.1' }, { title: '任意来源', value: '0.0.0.0' } ] )

watchEffect(() => void window.localStorage.setItem( 'showSpeed', tempConfig.showSpeed ) )
watchEffect(() => {
  window.localStorage.setItem( 'showQuickNodes', String( tempConfig.showQuickNodes ) )
  window.dispatchEvent( new Event( 'sfm-quick-nodes-toggle' ) )
})

const parseConfig = ( config = {} ) => {
  if ( config.apMode instanceof Object ) {
    if ( config.apMode.enabled !== void 0 ) tempConfig.apMode.enabled = config.apMode.enabled
    if ( config.apMode.compatibilityMode !== void 0 ) tempConfig.apMode.compatibilityMode = config.apMode.compatibilityMode
  }
  if ( config.startWithSingBox !== void 0 ) tempConfig.startWithSingBox = config.startWithSingBox
  if ( config.bindHost !== void 0 ) tempConfig.bindHost = config.bindHost
  if ( config.authorizationKey !== void 0 ) tempConfig.authorizationKey = config.authorizationKey
  if ( config.autoDownSub !== void 0 ) tempConfig.autoDownSub = config.autoDownSub
  if ( config.autoDownGeo instanceof Object && config.autoDownGeo.enabled !== void 0 ) tempConfig.autoDownGeo.enabled = config.autoDownGeo.enabled
  if ( config.immediateProtect !== void 0 ) tempConfig.immediateProtect = config.immediateProtect
  if ( config.ipv6 === true ) tempConfig.ipv6 = true
  if ( config.unifiedDelay !== void 0 ) tempConfig.unifiedDelay = config.unifiedDelay
}

const patchThis = async ( key = '' ) => {
  const data = {}
  const tempArr= key.split( '.' )
  let value = tempConfig
  tempArr.forEach( i => {
    if ( value[ i ] === void 0 ) throw( `${key} 不存在` )
    value = value[ i ]
  })
  data[ key ] = value
  return nfetch.patch( 'maho', data ).catch( e => CommonChecker( e, push ) )
}

const commonSetter = async ( name = '', key = '', addonTips = '' ) => {
  try {
    await patchThis( key )
    alert( `${name} 修改成功${addonTips} 喵` )
  }
  catch( e ) {
    alert( `${name} 修改失败，原因是：${e}` )
  }
  getConfig()
}

const getConfig = () => nfetch.get( 'maho' )
.then( ({ data }) => {
  parseConfig( data )
  version.value = data.version
  platform.value = data.platform === 'android'
}, CommonChecker )

const setKey = () => patchThis( 'authorizationKey' )
.then( () => {
  alert( 'api 验证密钥修改成功 喵' )
  localStorage.setItem( 'key', tempConfig.authorizationKey )
}, e => alert( `api 验证密钥修改失败，原因是：${e}` ) )
.finally( getConfig )

const setAPMode = () => commonSetter( '热点模式', 'apMode.enabled' )
const setCompatibilityMode = () => commonSetter( '兼容模式', 'apMode.compatibilityMode' )
const setStartWithSingBox = () => commonSetter( '核心跟随模块启动', 'startWithSingBox', '，将在模块下次启动时生效' )
const setAutoDownSub = () => commonSetter( '定时更新网络订阅', 'autoDownSub' )
const setAutoDownGeo = () => commonSetter( '定时更新 Geo 数据库', 'autoDownGeo.enabled' )
const setBindHost = () => commonSetter( '设置 api 响应范围', 'bindHost' )
const setIPV6 = () => commonSetter( '开启 ipv6', 'ipv6' )
const setUnifiedDelay = () => commonSetter( '统一延迟测速', 'unifiedDelay', '，将在下次启动或重启核心时生效' )
const setImmediateProtect = () => commonSetter( '核心启动时立即守护', 'immediateProtect' )

const reloadBaseConfig = () => nfetch.put( 'box/config', '' )
.then( () => alert( '核心配置重载成功 喵' ), e => CommonChecker( e, push ) )
.catch( e => alert( `核心配置重载失败，原因是：${e} 喵` ) )

const createSharedBaseConfig = () => nfetch.put( 'maho', '' )
.then( () => alert( '脱敏核心配置生成成功 喵' ), e => CommonChecker( e, push ) )
.catch( e => alert( `脱敏核心配置生成失败，原因是：${e} 喵` ) )

await getConfig()
.catch( e => CommonChecker( e, push ) )
.catch( e => {
  alert( e )
  push( '/settings' )
} )

</script>

<template>
<BasicItem title="模块设置">
  <template #default>
    <GridOutside>
      <template v-if="platform">
        <CheckboxVue name="apmode" label="热点模式" :action="setAPMode" v-model="tempConfig.apMode.enabled" />
        <CheckboxVue name="compatibility-mode" label="兼容模式" :action="setCompatibilityMode" v-model="tempConfig.apMode.compatibilityMode" />
      </template>
      <CheckboxVue name="start-with-sing-box" label="核心跟随模块启动" :action="setStartWithSingBox" v-model="tempConfig.startWithSingBox" />
      <RadiosVue name="bind-host" label="设置 api 响应范围" :opts="bindHostOpts" :action="setBindHost" v-model="tempConfig.bindHost" />
      <TextButton name="authorization-key" label="设置 api 验证密钥" placeholder="默认值：node" button="修改" :action="setKey" v-model="tempConfig.authorizationKey" />
      <CheckboxVue name="auto-down-sub" label="定时更新网络订阅" :action="setAutoDownSub" v-model="tempConfig.autoDownSub" />
      <CheckboxVue name="auto-down-geo" label="定时更新 Geo 数据库" :action="setAutoDownGeo" v-model="tempConfig.autoDownGeo.enabled" />
      <CheckboxVue name="immediate-protect" label="核心启动时立即守护" :action="setImmediateProtect" v-model="tempConfig.immediateProtect" />
      <CheckboxVue name="ipv6" label="开启 ipv6" :action="setIPV6" v-model="tempConfig.ipv6" />
      <CheckboxVue name="unified-delay" label="统一延迟测速（对齐 Clash Meta）" :action="setUnifiedDelay" v-model="tempConfig.unifiedDelay" />
      <CheckboxVue name="show-speed" label="面板显示速率" v-model="tempConfig.showSpeed" />
      <CheckboxVue name="show-quick-nodes" label="首页显示快捷节点" v-model="tempConfig.showQuickNodes" />
      <ButtonVue name="reload-base-config" label="重载核心配置" :action="reloadBaseConfig" />
      <ButtonVue name="create-shared-base-config" label="生成脱敏核心配置" :action="createSharedBaseConfig" />
      <div class="item">后端版本：{{ version }}</div>
    </GridOutside>
  </template>
  <template #footer>
    <button @click="push( { name: 'settings' } )">&nbsp;返回&nbsp;</button>
  </template>
</BasicItem>
</template>

<style scoped lang="less">
@import './CommonComponents/inputs-grid.less';
</style>