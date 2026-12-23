<script setup>
import { useRoute, useRouter } from 'vue-router'
import { ref, reactive } from 'vue'
import pfetch from 'pfetch'

import { testIPv4, testIPv4CIDR, testIPv6, testIPv6CIDR } from '../IPChecker.js'
import { CommonChecker } from '../FetchErrorChecker.js'

import MultiCheckboxOutside from '../CommonComponents/MultiCheckboxOutside.vue'
import CheckboxVue from '../CommonComponents/Checkbox.vue'
import TextareaVue from '../CommonComponents/Textarea.vue'
import SelectVue from '../CommonComponents/Select.vue'
import TextVue from '../CommonComponents/Text.vue'

const nfetch = new pfetch( { baseUrl: '/api/box/dns/servers/', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const { params: { id } } = useRoute()
const { push } = useRouter()

const otitle = ref( 'DNS 服务器' )
const onClick = ref( false )
const canClick = reactive({ back: true, delete: true, submit: true })
const addrList = reactive([])
const server = reactive({
  enabled: true,
  tag: '',
  address: [],
  address_resolver: '',
  address_strategy: '',
  strategy: '',
  client_subnet: '',
  detour: '',
  insecure: false,
  notice: ''
})
let tempTag = ''
const outboundsList = reactive([{ title: '不需要', value: '' }])
const dnsServersList = reactive([{ title: '不需要', value: '' }])
const strategies = reactive([
  { title: '使用全局配置', value: '' },
  { title: '优先 ipv4', value: 'prefer_ipv4' },
  { title: '优先 ipv6', value: 'prefer_ipv6' },
  { title: '仅 ipv4', value: 'ipv4_only' },
  { title: '仅 ipv6', value: 'ipv6_only' },
])

const checkType = address => {
  for ( const addr of address ) {
    if ( [ 'local', 'fakeip' ].includes( addr.toLowerCase() ) ) return false
    if ( addr.toLowerCase().startsWith( 'dhcp://' ) && address.length === 1 ) return false
    if ( addr.toLowerCase().startsWith( 'rcode://' ) ) return false
  }
  return true
}

const parseServer = async server => {
  try {
    const { enabled, tag, address, detour, strategy, address_resolver, address_strategy, insecure, client_subnet, notice } = server
    const nServer = {}
    if ( typeof enabled !== 'boolean' ) throw ( 'enabled 类型不合法' )
    if ( enabled === false ) nServer.enabled = false
    if ( tag === '' ) throw( '缺少 address' )
    {
      const { data: servers } = await nfetch.get( '' )
      const tempSet = new Set( servers.filter( server => server.tag !== tempTag ).map( server => server.tag ) )
      if ( tempSet.has( tag ) ) throw( 'tag 内容不可重复' )
    }
    nServer.tag = tag
    if ( address.length === 0 ) throw( '缺少 address' )
    if ( address_resolver !== void 0 && address_resolver === '' ) {
      nServer.address = address
    }
    if ( address.length === 1 ) nServer.address = address[ 0 ]
    if ( checkType( address ) ) {
      if ( detour === void 0 ) throw( '缺少 detour' )
      nServer.detour = detour
    }
    if ( strategy !== void 0 && strategy !== '' ) nServer.strategy = strategy
    if (
      nServer.address_resolver !== void 0 &&
      address_strategy !== void 0 &&
      address_strategy !== ''
    ) nServer.address_strategy = address_strategy
    if ( typeof insecure !== 'boolean' ) throw ( 'insecure 类型不合法' )
    if ( insecure === false ) nServer.insecure = false
    if ( client_subnet !== void 0 && client_subnet !== '' ) if ( typeof client_subnet !== 'string' ) {
      throw ( 'client_subnet 类型不合法' )
    } else if ( ! testIPv4( client_subnet ) && ! testIPv4CIDR( client_subnet ) && ! testIPv6( client_subnet ) && ! testIPv6CIDR( client_subnet ) ) {
      throw ( 'client_subnet 内容不合法' )
    } else nServer.client_subnet = client_subnet
    if ( notice !== void 0 && notice !== '' ) nServer.notice = notice
    return nServer
  }
  catch( e ) {
    alert( e )
    throw( e )
  }
}

const submit = async ({ target }) => {
  if ( onClick.value ) return
  const lastText = target.innerText
  onClick.value = true
  canClick.back = false
  canClick.delete = false
  target.innerText = '...'
  target.style.cursor = 'auto'
  return parseServer( server )
  .then( server => {
    if ( id === 'add' ) return { server, type: 'add' }
    return { server, type: 'edit', id: parseInt( id, 10 ) }
  } )
  .then( async data => {
    await nfetch.put( '', data ).catch( e => CommonChecker( e, push ) )
    alert( '提交成功 喵' )
    push( { name: 'dnsServersList' } )
  } )
  .catch( async e => {
    alert( `DNS 服务器信息提交失败，原因是：${e}` )
    target.innerText = '提交失败'
    await new Promise( r => setTimeout( r, 3000 ) )
    target.innerText = lastText
    target.style.cursor = ''
    onClick.value = false
    canClick.back = true
    if ( id !== 'add' ) canClick.delete = true
  } )
}

const deleteThis = async ({ target }) => {
  if ( onClick.value ) return
  if ( ! confirm( '确定要删除这个 DNS 服务器吗？' ) ) return
  const lastText = target.innerText
  onClick.value = true
  canClick.back = false
  canClick.submit = false
  target.innerText = '...'
  target.style.cursor = 'auto'
  return nfetch.delete( `${id}` )
  .then( () => {
    alert( '删除成功 喵' )
    push( { name: 'dnsServersList' } )
  }, e => CommonChecker( e, push ) )
  .catch( async e => {
    alert( `DNS 服务器失败，原因是：${e}` )
    target.innerText = '删除失败'
    await new Promise( r => setTimeout( r, 3000 ) )
    target.innerText = lastText
    target.style.cursor = ''
    onClick.value = false
    canClick.back = true
    canClick.submit = true
  } )
}

const initalizeData = async () => {
  if ( id === 'add' ) {
    otitle.value = '新增 DNS 服务器'
    canClick.delete = false
    return
  }
  otitle.value = `修改 ${id} 号 DNS 服务器`
  return nfetch.get( `${id}` )
  .then( ({ data: { enabled = true, tag = '', address = [],
    address_resolver = '', address_strategy = '',
    strategy = '', detour = '', insecure = false, client_subnet = '', notice = '' }
  }) => {
    if ( typeof address === 'string' ) address = [ address ]
    for ( const addr of address ) addrList.push({ title: addr, value: addr })
    server.enabled = enabled
    server.tag = tag
    server.address = address
    server.address_resolver = address_resolver
    server.address_strategy = address_strategy
    server.strategy = strategy
    server.detour = detour
    server.insecure = insecure
    server.client_subnet = client_subnet
    server.notice = notice
    tempTag = tag
  }, e => CommonChecker( e, push ) )
  .catch( e => { throw( `DNS 服务器信息获取失败，原因是：${e}` ) } )
}

await Promise.all( [
  initalizeData(),

  nfetch.get( '' ).then( ({ data }) => {
    for ( const server of data ) {
      const { enabled = true, tag, address } = server
      if ( ! enabled || tag === tempTag || address === 'fakeip' || address[ 0 ] === 'fakeip' ) continue
      dnsServersList.push( { title: tag, value: tag } )
    }
  }, e => CommonChecker( e, push ) ).catch( e => { throw( `出站和出站提供者信息获取失败，原因是：${e}` ) } ),
  
  nfetch.get( '/api/subs/infos' ).then( ({ data: { outbounds } }) => {
    for ( const outbound of outbounds ) {
      const { tag, type, enabled } = outbound
      if ( type === 'dns' || enabled === false ) continue
      outboundsList.push( { title: tag, value: tag } )
    }
  }, e => CommonChecker( e, push ) ).catch( e => { throw( `出站和出站提供者获取失败，原因是：${e}` ) } )
] )
.catch( e => {
  alert( e )
  push( '/dns' )
} ) 

</script>

<template>
<div class="otitle">{{otitle}}</div>
<div class="inner">
  <div class="grid-outside">
    <CheckboxVue name="tag" label="启用 DNS 服务器" v-model="server.enabled"/>
    <TextVue name="tag" label="DNS 服务器名称" v-model="server.tag"/>
    <SelectVue name="detour" label="DNS 服务器出站" :opts="outboundsList" v-model="server.detour"/>
    <SelectVue name="strategy" label="结果偏好" :opts="strategies" v-model="server.strategy"/>
    <SelectVue name="address_resolver" label="DNS 服务器地址解析器" :opts="dnsServersList" v-model="server.address_resolver"/>
    <SelectVue name="address_strategy" label="DNS 服务器解析偏好" :opts="strategies" v-model="server.address_strategy"/>
    <TextVue name="client-subnet" label="DNS 服务器查询递归子网" v-model="server.client_subnet"/>
    <CheckboxVue name="insecure" label="接受任何服务器证书" v-model="server.insecure"/>
  </div>
  <div class="gap"></div>
  <MultiCheckboxOutside name="final" title="DNS 服务器上游地址" :items="addrList" :canAdd="true" addTitle="添加上游地址" v-model="server.address"/>
  <div class="gap"></div>
  <TextareaVue name="notice" label="备注" v-model="server.notice" />
</div>
<div class="footbar">
  <button @click="submit" v-if="canClick.submit">&nbsp;提交&nbsp;</button>
  <button @click="deleteThis" v-if="canClick.delete">&nbsp;删除&nbsp;</button>
  <button v-if="canClick.back" @click="push( { name: 'dnsServersList' } )">&nbsp;返回&nbsp;</button>
</div>
</template>

<style scoped lang="less">
.inner {
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: flex-start;
  .grid-outside {
    display: grid;
    width: 100%;
    grid-template-columns: 1fr 1fr;
    grid-auto-rows: 1em;
    gap: 2vw;
    @media screen and ( orientation: portrait ) {
      grid-template-columns: 1fr;
      gap: 2vh;
    }
  }
}
</style>