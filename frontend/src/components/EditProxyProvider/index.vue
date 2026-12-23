<script setup>
import { useRoute, useRouter } from 'vue-router'
import { ref, reactive } from 'vue'
import pfetch from 'pfetch'

import { tempProvider, statuses, nameArr, providerArr, outboundsArr, initialization } from './ProviderInfo.js'
import { CommonChecker } from '../FetchErrorChecker.js'
import { formatProvider } from './ProviderFormatter.js'
import { parseProvider } from './ProviderParser.js'

import CheckboxText from '../CommonComponents/CheckboxText.vue'
import GridOutside from '../CommonComponents/GridOutside.vue'
import CheckboxVue from '../CommonComponents/Checkbox.vue'
import TextareaVue from '../CommonComponents/Textarea.vue'
import BasicItem from '../CommonComponents/BasicItem.vue'
import ButtonVue from '../CommonComponents/Button.vue'
import SelectVue from '../CommonComponents/Select.vue'
import TextVue from '../CommonComponents/Text.vue'

initialization()
const nfetch = new pfetch( { baseUrl: '/api/subs/', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const { push } = useRouter()
const { params: { id } } = useRoute()

const otitle = ref( '出站提供者' )
const onClick = ref( false )
const canClick = reactive( { back: true, delete: true, submit: true } )
const typeOpt = reactive( [ { title: '请选择出站提供者类型', value: '', disabled: true }, { title: '网络订阅', value: 'remote' }, { title: '本地文件', value: 'local' } ] )
const numberTextOpt = reactive( { number: true } )
const transOpts = reactive( [ { title: '不修改', value: '' }, { title: 'WebSocket', value: 'ws' }, { title: 'HTTP', value: 'h1' }, { title: 'HTTP2', value: 'h2' } ] )
const tfoOpts = reactive( [ { title: '不修改', value: '' }, { title: '强制开启', value: 'force-on' }, { title: '强制关闭', value: 'force-off' } ] )
const strategyOpts = reactive( [ { title: '不修改', value: '' }, { title: '使用全局 DNS strategy', value: 'as_is' },   { title: '优先 ipv4', value: 'prefer_ipv4' }, { title: '优先 ipv6', value: 'prefer_ipv6' }, { title: '仅 ipv4', value: 'ipv4_only' }, { title: '仅 ipv6', value: 'ipv6_only' } ] )
const detourOpts = reactive( [ { title: '不设置', value: '' },  ] )
const editContext = () => push( { name: 'EditContext', params: { id } } )

const submit = ({ target }) => {
  if ( onClick.value ) return
  const lastText = target.innerText
  onClick.value = true
  canClick.back = false
  canClick.delete = false
  target.innerText = '...'
  target.style.cursor = 'auto'
  return formatProvider()
  .then( provider => {
    if ( id === 'add' ) return { provider, type: 'add' }
    return { provider, type: 'edit', id: parseInt( id, 10 ) }
  } )
  .then( data => nfetch.put( '', data ).catch( e => CommonChecker( e, push ) ) )
  .then( ({ data }) => {
    if ( id === 'add' && tempProvider.type === 'local' ) {
      alert( '新增成功，现在去修改本地文件 喵' )
      push( { name: 'EditContext', params: { id: data } } )
    }
    alert( '提交成功 喵' )
    push( { name: 'proxyProvidersList' } )
  } )
  .catch( async e => {
    alert( `出站提供者信息提交失败，原因是：${e}` )
    target.innerText = '提交失败'
    await new Promise( r => setTimeout( r, 3000 ) )
    target.innerText = lastText
    target.style.cursor = ''
    onClick.value = false
    canClick.back = true
    if ( id !== 'add' ) canClick.delete = true
  } )
}

const deleteThis = ({ target }) => {
  if ( onClick.value ) return
  if ( ! confirm( '确定要删除这个出站提供者吗？' ) ) return
  const lastText = target.innerText
  onClick.value = true
  canClick.back = false
  canClick.submit = false
  target.innerText = '...'
  target.style.cursor = 'auto'
  return nfetch.delete( `${id}` )
  .then( () => {
    alert( '删除成功 喵' )
    push( { name: 'proxyProvidersList' } ) 
  }, e => CommonChecker( e, push ) )
  .catch( async e => {
    alert( `出站提供者删除失败，原因是：${e}` )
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
    otitle.value = '新增出站提供者'
    canClick.delete = false
    return
  }
  otitle.value = `修改 ${id} 号出站提供者`
  return Promise.all( [
    nfetch.get( '/api/subs/infos' )
      .then( ({ data: { outbounds = [] } }) => {
        for ( const { enabled = true, tag, type } of outbounds ) {
          if ( ! enabled || type === 'dns' ) continue
          detourOpts.push( { title: tag, value: tag } )
        }
      } ),
    nfetch.get( `list/${id}` )
      .then( ({ data }) => parseProvider( data ) ),
  ] )
  .catch( e => CommonChecker( e, push ) )
  .catch( e => { throw( `出站提供者信息获取失败，原因是：${e}` ) } ) 
}

await initalizeData()
.then( () => nfetch.get( 'infos' )
  .catch( e => CommonChecker( e, push ) )
  .catch( e => { throw( `订阅名称及出站名称获取失败，原因是：${e}` ) } )
)
.then( ({ providers = [], names = [], outbounds = [] }) => {
  for ( const { name } of providers ) { providerArr.push( name ) }
  for ( const n of names ) { nameArr.push( n ) }
  for ( const o of outbounds ) { outboundsArr.push( o ) }
} )
.catch( e => {
  alert( `${e} 喵` )
  push( '/providers' )
} )

</script>

<template>
<BasicItem :title="otitle">
  <template #default>
    <GridOutside>
      <CheckboxVue name="enabled" label="可否被引用" v-model="tempProvider.enabled" />
      <TextVue name="name" label="出站提供者名称" placeholder="请输入订阅名称" v-model="tempProvider.name" />
      <SelectVue name="type" label="出站提供者类型" :opts="typeOpt" v-model="tempProvider.type" />
      <CheckboxVue name="enable-healthcheck" label="定时测试提供者内出站" v-model="tempProvider.enable_healthcheck"/>
      <TextVue name="healthcheck-url" label="提供者内出站测试地址" placeholder="默认值：https://www.gstatic.com/generate_204" v-model="tempProvider.healthcheck_url" />
      <TextVue name="healthcheck-interval" label="提供者内出站测试间隔" placeholder="默认值：1m" v-model="tempProvider.healthcheck_interval" />
      <template v-if="tempProvider.type === 'remote'">
        <TextVue name="sublink" label="订阅链接" placeholder="请输入订阅链接" v-model="tempProvider.subLink" />
        <CheckboxText name="user-agent" label="订阅拉取 UA" placeholder="默认值：clashmeta" v-model:status="statuses.userAgent" v-model="tempProvider.userAgent" />
        <CheckboxText name="timeout" label="订阅拉取打断间隔" placeholder="默认值：15（单位：s）" :opt="numberTextOpt" v-model:status="statuses.timeout" v-model="tempProvider.timeout" />
        <TextVue name="interval" label="订阅拉取间隔" placeholder="默认值：3600（单位：s，置 0 将不会自动更新）" :opt="numberTextOpt" v-model="tempProvider.interval" />
        <CheckboxVue name="subInfo" label="拉取订阅时查询订阅信息" v-model="tempProvider.subInfo" />
      </template>
      <template v-else>
        <ButtonVue v-if="id !== 'add'" name="context" label="修改文件" :action="editContext" />
      </template>
    </GridOutside>
    <div class="gap"></div>
    <GridOutside title="修改提供者内出站设置">
      <CheckboxText name="extra-prefix" label="名称前缀" v-model="tempProvider.extra.prefix" v-model:status="statuses.extra.prefix" />
      <CheckboxText name="extra-suffix" label="名称后缀" v-model="tempProvider.extra.suffix" v-model:status="statuses.extra.suffix" />
      <CheckboxText name="extra-extra" label="修改传输层 host" placeholder="格式：a.b.c" v-model="tempProvider.extra.host" v-model:status="statuses.extra.host" />
      <CheckboxText name="extra-path" label="修改传输层 path" placeholder="格式：/abcd" v-model="tempProvider.extra.path" v-model:status="statuses.extra.path" />
      <CheckboxText name="extra-max-early-data" label="修改传输层 maxEarlyData" placeholder="推荐值：2048" :opt="numberTextOpt" v-model="tempProvider.extra.maxEarlyData" v-model:status="statuses.extra.maxEarlyData" />
      <CheckboxVue name="extra-xray" label="出站适配 Xray-Core 后端" v-model="tempProvider.extra.xray" />
      <SelectVue name="extra-trans" :opts="transOpts" label="强制添加传输层" v-model="tempProvider.extra.trans" />
      <CheckboxText name="extra-sni" label="修改 TLS sni" placeholder="格式：a.b.c" v-model="tempProvider.extra.sni" v-model:status="statuses.extra.sni" />
      <CheckboxVue name="extra-insecure" label="TLS 强制 insecure" v-model="tempProvider.extra.insecure"/>
      <CheckboxVue name="extra-dta" label="域名转 IP" v-model="tempProvider.extra.dta"/>
      <CheckboxVue name="extra-kill-huoxing" label="我不想要火星文" v-model="tempProvider.extra.killHuoXing"/>
      <CheckboxVue name="extra-uot" label="强制 uot（ss/socks）" v-model="tempProvider.extra.uot"/>
      <SelectVue name="extra-tfo" :opts="tfoOpts" label="修改 tfo" v-model="tempProvider.extra.tfo"/>
      <SelectVue name="extra-storeLastIP" :opts="tfoOpts" label="是否缓存上次拨号成功的地址" v-model="tempProvider.extra.storeLastIP"/>
      <SelectVue name="extra-strategy" :opts="strategyOpts" label="修改出站域名解析模式" v-model="tempProvider.extra.strategy"/>
      <SelectVue name="extra-detour" :opts="detourOpts" label="设置出站上游" v-model="tempProvider.extra.detour"/>
    </GridOutside>
    <div class="gap"></div>
    <GridOutside title="VMess 出站额外操作">
      <CheckboxText name="extra-alterid" label="修改 alterId" placeholder="0" :opt="numberTextOpt" v-model="tempProvider.extra.alterId" v-model:status="statuses.extra.alterId" />
      <CheckboxVue name="extra-xudp" label="使用 xudp 为 UDP 编码" v-model="tempProvider.extra.xudp" />
    </GridOutside>
    <div class="gap"></div>
    <TextareaVue name="notice" label="备注" v-model="tempProvider.notice" />
  </template>
  <template #footer>
    <button v-show="canClick.submit" @click="submit">&nbsp;提交&nbsp;</button>
    <button v-show="canClick.delete" @click="deleteThis">&nbsp;删除&nbsp;</button>
    <button v-show="canClick.back" @click="push( { name: 'proxyProvidersList' } )">&nbsp;返回&nbsp;</button>
  </template>
</BasicItem>
</template>

<style scoped lang="less">
@import '../CommonComponents/inputs-grid.less';
</style>