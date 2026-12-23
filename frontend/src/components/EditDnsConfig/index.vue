<script setup>
import { useRouter } from 'vue-router'
import { reactive } from 'vue'
import pfetch from 'pfetch'

import { testIPv4, testIPv4CIDR, testIPv6 } from '../IPChecker.js'
import { CommonChecker } from '../FetchErrorChecker.js'

import GridOutside from '../CommonComponents/GridOutside.vue'
import CheckboxVue from '../CommonComponents/Checkbox.vue'
import TextareaVue from '../CommonComponents/Textarea.vue'
import BasicItem from '../CommonComponents/BasicItem.vue'
import ButtonVue from '../CommonComponents/Button.vue'
import SelectVue from '../CommonComponents/Select.vue'
import TextVue from '../CommonComponents/Text.vue'

const nfetch = new pfetch( { baseUrl: '/api/box/dns/', headers: { authorization: window.localStorage.getItem( 'key' ) } } )

const { push } = useRouter()
const config = reactive( { final: '', strategy: '', disable_cache: false, disable_expire: false, lazy_cache: false, independent_cache: false, reverse_mapping: false, mapping_override: false, client_subnet: '', notice: '' } )
const strategies = reactive( [ { title: '双栈解析', value: '' }, { title: '优先 ipv4', value: 'prefer_ipv4' }, { title: '优先 ipv6', value: 'prefer_ipv6' }, { title: '仅 ipv4', value: 'ipv4_only' }, { title: '仅 ipv6', value: 'ipv6_only' } ] )
const dnsServers = reactive([ { title: '使用第一个 DNS 服务器', value: '' } ])

const notWelcome = () => void alert( '前方正在施工 喵' )

const checkIP = async value => {
  if ( value === '' ) return
  if ( testIPv4( value ) ) return
  if ( testIPv6( value ) ) return
  if ( testIPv4CIDR( value ) ) return
  if ( testIPv6CIDR( value ) ) return
  alert( `client_subnet 修改失败，原因是：内容不合法` )
} 

const handleData = item => {
  const obj = {}
  obj[ item ] = config[ item ]
  return obj
}

const patchConfig = ( item, msg ) => nfetch.patch( '', handleData( item ) )
.then( () => alert( `${msg} 修改成功 喵` ), e => CommonChecker( e, push ) )
.catch( e => alert( `${msg} 修改失败，原因是：${e}` ) )

await Promise.all([
  nfetch.get('')
  .then( ({ data: {
    final = '', strategy = '', disable_cache = false, disable_expire = false, lazy_cache = false, independent_cache = false,
    reverse_mapping = false, mapping_override = false, client_subnet = '', notice = '', } }) => {
    config.final = final
    config.strategy = strategy
    config.disable_cache = disable_cache
    config.disable_expire = disable_expire
    config.lazy_cache = lazy_cache
    config.independent_cache = independent_cache
    config.reverse_mapping = reverse_mapping
    config.mapping_override = mapping_override
    config.client_subnet = client_subnet
    config.notice = notice
  }, e => CommonChecker( e, push ) )
  .catch( e => { throw( `DNS 设置获取失败，原因是：${e}` ) } ),

  nfetch.get( 'servers' )
  .then( ({ data }) => { for ( const { tag } of data ) dnsServers.push( { title: tag, value: tag } ) }, e => CommonChecker( e, push ) )
  .catch( e => { throw( `DNS 服务器列表获取失败，原因是：${e}` ) } )
])
.catch( e => {
  alert( e )
  push( '/dns' )
} )


</script>

<template>
<BasicItem title="DNS 设置">
<template #default>
  <GridOutside>
    <ButtonVue name="servers" label="修改 DNS 服务器" :action="() => push( { name: 'dnsServersList' } )"></ButtonVue>
    <ButtonVue name="rules" label="修改 DNS 规则" :action="notWelcome"></ButtonVue>
    <ButtonVue name="fakeip" label="修改 FakeIP 设置" :action="() => push( { name: 'fakeip' } )"></ButtonVue>
    <SelectVue name="strategy" label="默认结果偏好" :opts="strategies" :action="() => patchConfig( 'strategy', '默认结果偏好' )" v-model="config.strategy" />
    <CheckboxVue name="disable-cache" label="禁用 DNS 缓存" :action="() => patchConfig( 'disable_cache', '禁用 DNS 缓存' )" v-model="config.disable_cache" />
    <CheckboxVue name="disable-expire" label="禁用 DNS 缓存过期" :action="() => patchConfig( 'disable_expire', '禁用 DNS 缓存过期' )" v-model="config.disable_expire" />
    <CheckboxVue name="lazy-cache" label="惰性 DNS 缓存" :action="() => patchConfig( 'lazy_cache', '惰性 DNS 缓存' )" v-model="config.lazy_cache" />
    <CheckboxVue name="independent-cache" label="DNS 缓存隔离" :action="() => patchConfig( 'independent_cache', 'DNS 缓存隔离' )" v-model="config.independent_cache" />
    <CheckboxVue name="reverse-mapping" label="启用域名映射反查" :action="() => patchConfig( 'reverse_mapping', '启用域名映射反查' )" v-model="config.reverse_mapping" />
    <CheckboxVue name="mapping-override" label="启用域名映射覆写" :action="() => patchConfig( 'mapping_override', '启用域名映射覆写' )" v-model="config.mapping_override" />
    <TextVue name="client-subnet" label="设置递归子网" :opt="{ lazy: true }" :action="ip => checkIP( ip ).then( () => patchConfig( 'client_subnet', '设置递归子网' ) )" v-model="config.client_subnet" />
    <SelectVue name="final" label="兜底 DNS 服务器" :opts="dnsServers" :action="() => patchConfig( 'final', '兜底 DNS 服务器' )" v-model="config.final" />
  </GridOutside>
  <div class="gap"></div>
  <TextareaVue name="notice" label="备注" v-model="config.notice" button="提交" :action="() => patchConfig( 'notice', '备注' )" />
</template>
<template #footer>
  <button @click="push( { name: 'settings' } )">&nbsp;返回&nbsp;</button>
</template>
</BasicItem>
</template>

<style scoped lang="less">
@import '../CommonComponents/inputs-grid.less';
.inner {
  grid-template-columns: repeat( auto-fill, minmax( 180px, 1fr ) );
  grid-auto-rows: v-bind( gridHeight );
  gap: 4vw;
  @media screen and ( orientation: portrait ) {
    grid-template-columns: repeat( auto-fill, minmax( 120px, 1fr ) );
    gap: 4vh;
  }
  .list {
    display: grid;
    grid-template-columns: 1fr;
    grid-template-rows: auto;
    border-radius: 2.5vw;
    border-style: none;
    padding: 3vw 1vw;
    box-shadow: 0 0 2vw 0.8vw var( --main-color-aa );
    cursor: pointer;
    &:hover {
      box-shadow: 0 0 2vw 0.8vw var( --focus-color-aa );
      .name {
        color: var( --focus-color );  
      }
    }
    @media screen and ( orientation: portrait ) {
      padding: 3vh 1vh;
      border-radius: 2.5vh;
      box-shadow: 0 0 2vh 0.8vh var( --main-color-aa );
      &:hover {
        box-shadow: 0 0 2vh 0.8vh var( --focus-color-aa );
      }
    }
    .name {
      font-weight: bold;
      font-size: 1.5em;
      color: var( --main-color );
      display: flex;
      text-align: center;
      justify-content: center;
      align-items: center;
    }
  }
}
</style>