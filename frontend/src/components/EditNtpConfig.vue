<script setup>
import { useRouter } from 'vue-router'
import { reactive } from 'vue'
import pfetch from 'pfetch'

import { CommonChecker } from './FetchErrorChecker.js'

import GridOutside from './CommonComponents/GridOutside.vue'
import TextareaVue from './CommonComponents/Textarea.vue'
import CheckboxVue from './CommonComponents/Checkbox.vue'
import BasicItem from './CommonComponents/BasicItem.vue'
import TextVue from './CommonComponents/Text.vue'

const nfetch = new pfetch( { baseUrl: '/api/box/ntp', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const { push } = useRouter()
const tempConfig = reactive({
  enabled: false,
  server: '',
  server_port: '',
  interval: '',
  notice: ''
})
const serverOpt = reactive({ trim: true })
const serverPortOpt = reactive({ trim: true, number: true })
const intervalOpt = reactive({ trim: true })


const checkConfig = async ( config = {} ) => {
  for ( const k of Object.keys( config ) ) {
    const value = config[ k ]
    switch( k ) {
      case 'enabled': {
        if ( typeof value !== 'boolean' ) throw( 'enabled 不合法' )
        break
      }
      case 'server': {
        if ( typeof value !== 'string' ) throw( 'server 不合法' )
        try {
          new URL( `http://${value}` )
        }
        catch( e ) {
          throw( 'server 值不合法' )
        }
        break
      }
      case 'server_port': {
        if ( typeof value !== 'number' ) throw( 'server_port 不合法' )
        if ( value < 0 || value > 65535 ) throw( 'server_port 值不合法' )
        break
      }
      case 'interval': {
        if ( typeof value !== 'string' ) throw( 'interval 类型不合法' )
        const reg = /^(\d+[Hh])?(\d+[Mm])?(\d+[Ss])?$/
        if ( ! reg.test( value ) ) throw( 'interval 不合法' )
        break
      }
      case 'notice': {
        if ( typeof value !== 'string' ) throw( 'notice 不合法' )
        break
      }
      default: {
        throw( '不存在的项目' )
      }
    }
  }
}

const putThis = () => {
  const data = { ...tempConfig }
  if ( data.server === '' ) delete data.server
  if ( data.server_port === '' ) delete data.server_port
  if ( data.interval === '' ) delete data.interval
  if ( data.notice === '' ) delete data.notice
  return checkConfig( data )
  .then( () => nfetch.put( '', data )
    .then( () => {
      alert( '内置 NTP 配置修改成功' )
      push( { name: 'settings' } )
    }, e => CommonChecker( e, push ) )
  )
  .catch( e => alert( `内置 NTP 配置修改失败，原因是：${e}` ) )
}

await nfetch.get( '' )
.then( ({ data: { enabled = false, server = '', server_port = '', interval = '', notice = '' } }) => {
  tempConfig.enabled = enabled
  tempConfig.server = server
  tempConfig.server_port = server_port
  tempConfig.interval = interval
  tempConfig.notice = notice
}, e => CommonChecker( e, push ) )
.catch( e => {
  alert( `内置 NTP 配置获取失败，原因是：${e}` )
  push( '/settings' )
} )

</script>

<template>
<BasicItem title="内置 NTP">
  <template #default>
    <GridOutside>
      <CheckboxVue name="enabled" label="开启内置 NTP" v-model="tempConfig.enabled" />
      <TextVue name="server" label="设置上游 NTP" palceholder="上游 NTP 服务器地址。e.g：time.apple.com" v-model="tempConfig.server" :opt="serverOpt" />
      <TextVue name="server_port" label="设置 NTP 端口" palceholder="NTP 服务端口。e.g：233" v-model="tempConfig.server_port" :opt="serverPortOpt" />
      <TextVue name="interval" label="NTP 校正间隔" palceholder="带单位的校正间隔。e.g：10m" v-model="tempConfig.interval" :opt="intervalOpt" />
      <TextareaVue name="notice" label="备注" v-model="tempConfig.notice" />
    </GridOutside>
  </template>
  <template #footer>
    <button @click="putThis">&nbsp;提交&nbsp;</button>
    <button @click="push( { name: 'settings' } )">&nbsp;返回&nbsp;</button>
  </template>
</BasicItem>
</template>

<style scoped lang="less">
@import './CommonComponents/inputs-grid.less';
</style>