<script setup>
import { useRouter } from 'vue-router'
import { reactive } from 'vue'
import pfetch from 'pfetch'

import { CommonChecker } from './FetchErrorChecker.js'

import GridOutside from './CommonComponents/GridOutside.vue'
import TextareaVue from './CommonComponents/Textarea.vue'
import CheckboxVue from './CommonComponents/Checkbox.vue'
import BasicItem from './CommonComponents/BasicItem.vue'
import SelectVue from './CommonComponents/Select.vue'
import TextVue from './CommonComponents/Text.vue'

const nfetch = new pfetch( { baseUrl: '/api/box/log', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const { push } = useRouter()
const tempConfig = reactive({
  disabled: false,
  level: 'info',
  output: 'box.log',
  timestamp: true,
  notice: '',
})
const levels = reactive( [ { title: 'trace', value: 'trace' }, { title: 'debug', value: 'debug' }, { title: 'info', value: 'info' }, { title: 'warn', value: 'warn' }, { title: 'error', value: 'error' }, { title: 'fatal', value: 'fatal' }, { title: 'panic', value: 'panic' } ] )
const outputOpt = reactive( { trim: true } )

const putThis = () => nfetch.put( '', tempConfig )
.then( () => {
  alert( '核心日志设置修改成功 喵' )
  push( { name: 'settings' } )
}, e => CommonChecker( e, push ) )
.catch( e => alert( `核心日志设置修改失败，原因是：${e}` ) )

await nfetch.get( '' )
.then( ({ data: { disabled = false, level = 'info', output = 'box.log', timestamp = true, notice = '' } }) => {
  tempConfig.disabled = disabled
  tempConfig.level = level
  tempConfig.output = output
  tempConfig.timestamp = timestamp
  tempConfig.notice = notice
}, e => CommonChecker( e, push ) )
.catch( e => {
  alert( `核心日志设置获取失败，原因是：${e}` )
  push( '/settings' )
} )

</script>

<template>
<BasicItem title="核心日志">
  <template #default>
    <GridOutside>
      <CheckboxVue name="disabled" label="禁用日志" v-model="tempConfig.disabled" />
      <SelectVue name="level" label="日志等级" :opts="levels" v-model="tempConfig.level"/>
      <TextVue name="output" label="日志缓存地址" v-model="tempConfig.output" :opt="outputOpt" />
      <CheckboxVue name="timestamp" label="输出日志时带时间戳" v-model="tempConfig.timestamp" />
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