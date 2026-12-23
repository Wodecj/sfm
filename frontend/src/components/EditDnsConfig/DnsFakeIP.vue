<script setup>
import { useRouter } from 'vue-router'
import { reactive } from 'vue'
import pfetch from 'pfetch'

import { testIPv4CIDR, testIPv6CIDR } from '../IPChecker.js'
import { CommonChecker } from '../FetchErrorChecker.js'

import GridOutside from '../CommonComponents/GridOutside.vue'
import TextareaVue from '../CommonComponents/Textarea.vue'
import CheckboxVue from '../CommonComponents/Checkbox.vue'
import BasicItem from '../CommonComponents/BasicItem.vue'
import TextVue from '../CommonComponents/Text.vue'

const { push } = useRouter()
const nfetch = new pfetch( { baseUrl: '/api/box/dns/fakeip', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const config = reactive( { enabled: false, inet4_range: '', inet6_range: '', notice: '' } )

const getLegalConfig = async () => {
  const { enabled, inet4_range, inet6_range, notice } = config
  const body = { enabled }
  if ( inet4_range !== '' ) {
    if ( ! testIPv4CIDR( inet4_range ) ) throw( '下发 IPv4 地址范围 不合法' )
    body.inet4_range = inet4_range
  }
  if ( inet6_range !== '' ) {
    if ( ! testIPv6CIDR( inet6_range ) ) throw( '下发 IPv6 地址范围 不合法' )
    body.inet6_range = inet6_range
  }
  if ( notice !== '' ) body.notice = notice
  return body
}

const submit = () => getLegalConfig()
.then( data => nfetch.put( '', data )
  .then( () => {
    alert( '修改成功 喵' )
    push( { name: 'dns' } )
  }, e => CommonChecker( e, push ) )
  .catch( e => alert( `FakeIP 设置修改失败，原因是：${e}` ) )
)
.catch( e => alert( `${e} 喵` ) ) 

await nfetch.get( '' ).then( ({ data }) => {
  for ( const key of Object.keys( data ) ) config[ key ] = data[ key ]
}, e => CommonChecker( e, push ) )
.catch( e => {
  alert( `FakeIP 设置获取失败，原因是：${e}` )
  push( '/dns' )
} )

</script>

<template>
<BasicItem title="FakeIP 设置">
<template #default>
  <GridOutside>
    <CheckboxVue label="启动 FakeIP 支持" v-model="config.enabled" />
    <TextVue label="下发 IPv4 地址范围" v-model="config.inet4_range" />
    <TextVue label="下发 IPv6 地址范围" v-model="config.inet6_range" />
  </GridOutside>
  <div class="gap"></div>
  <TextareaVue name="notice" label="备注" v-model="config.notice" />
</template>
<template #footer>
  <button @click="submit">&nbsp;提交&nbsp;</button>
  <button @click="push( { name: 'dns' } )">&nbsp;返回&nbsp;</button>
</template>
</BasicItem>
</template>

<style scoped lang="less">
@import '../CommonComponents/inputs-grid.less';
</style>