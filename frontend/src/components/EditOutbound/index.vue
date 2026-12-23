<script setup>
import { useRoute, useRouter } from 'vue-router'
import { ref, reactive, computed } from 'vue'
import pfetch from 'pfetch'

import { tempOutbound, providerArr, outboundsArr, initialization, outboundTag, statuses } from './OutboundInfo.js'
import { formatOutbound } from './OutboundFormatter.js'
import { CommonChecker } from '../FetchErrorChecker.js'
import { parseOutbound } from './OutboundParser.js'

import MultiCheckboxOutside from '../CommonComponents/MultiCheckboxOutside.vue'
import GridOutside from '../CommonComponents/GridOutside.vue'
import CheckboxVue from '../CommonComponents/Checkbox.vue'
import BasicItem from '../CommonComponents/BasicItem.vue'
import SelectVue from '../CommonComponents/Select.vue'
import RadioVue from '../CommonComponents/Radio.vue'
import TextVue from '../CommonComponents/Text.vue'

initialization()
const nfetch = new pfetch( { baseUrl: '/api/box/outbounds/', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const { params: { id } } = useRoute()
const { push } = useRouter()

const otitle = ref( '修改出站' )
const onClick = ref( false )
const canClick = reactive({ back: true, delete: true, submit: true })
const typeOpts = reactive( [ { value: '', title: '请选择出站类型', disabled: true }, { value: 'selector', title: '手动选择' }, { value: 'urltest', title: '自动选择' } ] )
const types = reactive( [ { title: 'HTTP', value: 'http' }, { title: 'SOCKS', value: 'socks' }, { title: 'SS', value: 'shadowsocks' }, { title: 'SSR', value: 'shadowsocksr' }, { title: 'VM', value: 'vmess' }, { title: 'VL', value: 'vless' }, { title: 'Trj', value: 'trojan' }, { title: 'Hy', value: 'hysteria' }, { title: 'Hy2', value: 'hysteria2' }, { title: 'WG', value: 'wireguard' }, { title: 'TC', value: 'tuic' } ] )
const numberText = reactive( { number: true } )
const includeArr = reactive([])
const portArr = reactive([])
const outsArr = computed(() => [ { title: '不设置', value: '' }, ...tempOutbound.outbounds.map( o => ({ title: o, value: o }) ) ])

const submit = ({ target }) => {
  if ( onClick.value ) return
  const lastText = target.innerText
  onClick.value = true
  canClick.back = false
  canClick.delete = false
  target.innerText = '...'
  target.style.cursor = 'auto'
  return formatOutbound()
  .then( outbound => {
    if ( id === 'add' ) return { outbound, type: 'add' }
    return { outbound, type: 'edit', id: parseInt( id, 10 ) }
  } )
  .then( data => nfetch.put( '', data ).catch( e => CommonChecker( e, push ) ) )
  .then( () => {
    alert( '提交成功 喵' )
    push( { name: 'outboundsList' } )
  } )
  .catch( async e => {
    alert( `出站信息提交失败，原因是：${e}` )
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
  if ( ! confirm( '确定要删除这个出站吗？' ) ) return
  const lastText = target.innerText
  onClick.value = true
  canClick.back = false
  canClick.submit = false
  target.innerText = '...'
  target.style.cursor = 'auto'
  return nfetch.delete( `${id}` )
  .then( () => {
    alert( '删除成功 喵' )
    push( { name: 'outboundsList' } ) 
  }, e => CommonChecker( e, push ) )
  .catch( async e => {
    alert( `出站删除失败，原因是：${e}` )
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
    otitle.value = '新增出站'
    canClick.delete = false
    return
  }
  otitle.value = `修改 ${id} 号出站`
  return nfetch.get( `${id}` )
  .then( r => parseOutbound( r.data ), e => CommonChecker( e, push ) )
  .catch( e => { throw( `出站信息获取失败，原因是：${e.data}` ) } )
}

await initalizeData()
.then( () => nfetch.get( '/api/subs/infos' )
  .catch( e => CommonChecker( e, push ) )
  .catch( e => { throw( `出站提供者名称及出站名称获取失败，原因是：${e}` ) } )
)
.then( ({ data: { providers = [], outbounds = [], includes = [], ports = [] } }) => {
  for ( const { enabled = true, name } of providers ) {
    if ( ! enabled ) continue
    providerArr.push( { title: name, value: name } )
  }
  for ( const { enabled = true, tag, type } of outbounds ) {
    if ( ! enabled || tag === outboundTag.value || type === 'dns' ) continue
    outboundsArr.push( { title: tag, value: tag } )
  }
  for ( const item of includes ) includeArr.push( { title: item, value: item } )
  for ( const item of ports ) portArr.push( { title: item, value: item } )
} )
.catch( e => {
  alert( `${e} 喵` )
  push( '/outbounds' )
} )

</script>

<template>
<BasicItem :title="otitle">
  <template #default>
    <GridOutside>
      <CheckboxVue name="enabled" label="启用出站" v-model="tempOutbound.enabled" />
      <TextVue name="tag" label="出站名称" placeholder="出站名称" v-model="tempOutbound.tag" />
      <SelectVue name="type" label="出站类型" :opts="typeOpts" v-model="tempOutbound.type" />
      <template v-if="tempOutbound.type === 'selector'">
        <SelectVue v-if="tempOutbound.outbounds.length > 0" name="default" label="默认出站" :opts="outsArr" v-model="tempOutbound.defaultOut" />
        <CheckboxVue name="fallbackd" label="延迟测试后回落" v-model="tempOutbound.fallbackd" />
      </template>
      <template v-if="tempOutbound.type === 'urltest'">
        <TextVue name="url" label="出站测试地址" placeholder="默认值：https://www.gstatic.com/generate_204" v-model="tempOutbound.url" />
        <TextVue name="interval" label="出站测试间隔" placeholder="默认值：3m" v-model="tempOutbound.interval" />
        <TextVue name="tolerance" label="出站测试容差" placeholder="默认值：50（单位：ms）" :opt="numberText" v-model="tempOutbound.tolerance" />
        <TextVue name="idle" label="出站空闲超时" placeholder="默认值：30m（出站测试间隔必须小于出站空闲超时）" :opt="numberText" v-model="tempOutbound.idle" />
      </template>
      <CheckboxVue v-if="tempOutbound.type === 'selector' || tempOutbound.type === 'urltest'" name="interrupt" label="切换时打断连接" v-model="tempOutbound.interrupt" />
    </GridOutside>
    <div class="gap"></div>
    <template v-if="tempOutbound.type === 'selector' || tempOutbound.type === 'urltest'">
      <MultiCheckboxOutside name="outbounds" title="出站嵌套" :items="outboundsArr" v-model="tempOutbound.outbounds" />
      <div class="gap"></div>
      <MultiCheckboxOutside name="providers" title="引用出站提供者" :items="providerArr" :status="! statuses.useAll" v-model="tempOutbound.providers">
        ：
        <RadioVue name="providers" label="全部" :value="true" v-model="statuses.useAll" />
        <RadioVue name="providers" label="部分" :value="false" v-model="statuses.useAll" />
      </MultiCheckboxOutside>
      <div class="gap"></div>
      <MultiCheckboxOutside name="includes" title="筛选出站名称（包含）" :items="includeArr" v-model="tempOutbound.includes" :canAdd="true" addTitle="添加筛选项" placeholder="正则表达式" />
      <div class="gap"></div>
      <GridOutside>
        <TextVue name="excludes" label="筛选出站名称（排除）" placeholder="正则表达式" v-model="tempOutbound.excludes" />
      </GridOutside>
      <div class="gap"></div>
      <MultiCheckboxOutside name="types" title="筛选出站类型" :items="types" v-model="tempOutbound.types" />
      <div class="gap"></div>
      <MultiCheckboxOutside name="ports" title="筛选出站端口" :items="portArr" v-model="tempOutbound.ports" :canAdd="true" addTitle="添加筛选项" placeholder="示例：80,8080,80:8080,80:,:8080" />
    </template>
  </template>
  <template #footer>
    <button @click="submit" v-if="canClick.submit">&nbsp;提交&nbsp;</button>
    <button @click="deleteThis" v-if="canClick.delete">&nbsp;删除&nbsp;</button>
    <button v-if="canClick.back" @click="push( { name: 'outboundsList' } )">&nbsp;返回&nbsp;</button>
  </template>
</BasicItem>
</template>

<style scoped lang="less">
@import '../CommonComponents/inputs-grid.less';
</style>