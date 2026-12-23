<script setup>
import { useRoute, useRouter } from 'vue-router'
import { VAceEditor } from 'vue3-ace-editor'
import pfetch from 'pfetch'
import { ref } from 'vue'

import { CommonChecker } from '../FetchErrorChecker.js'
import './aceconfig.js'

const context = ref( '' )
const { push } = useRouter()
const { params: { id } } = useRoute()
const nfetch = new pfetch( { baseUrl: `/api/ctx/${id}`, headers: { authorization: window.localStorage.getItem( 'key' ) } } )

const submit = () => nfetch.put( '', { context: context.value } )
.then( () => {
  alert( '本地文件修改成功' )
  push( { name: 'providerDetail', params: { id } } )
}, e => CommonChecker( e, push ) )
.catch( e => alert( `本地文件修改失败，原因是：${e}` ) )

await nfetch.get( '' )
.then( ({ data }) => { context.value = data }, e => CommonChecker( e, push) )
.catch( e => {
  alert( `本地文件内容获取失败，原因是：${e}` )
  push( { name: 'providerDetail', params: { id } } )
} )

</script>

<template>
  <div class="otitle">修改 {{ id }} 号本地文件</div>
  <div class="inner v-ace-editor">
    <VAceEditor
      v-model:value="context"
      lang="yaml"
      theme="chrome"
      style="width: 100%; height: 100%;"
      :options="{
        useWorker: true,
        enableBasicAutocompletion: true,
        enableSnippets: true,
        enableLiveAutocompletion: true,
      }"
    />
  </div>
  <div class="footbar">
    <button @click="submit">&nbsp;提交&nbsp;</button>
    <button @click="push( { name: 'providerDetail', params: { id } } )">&nbsp;返回&nbsp;</button>
  </div>
</template>

<style lang="less">
  .v-ace-editor {
    height: 100%;
    overflow: hidden;
    * {
      font-size: 1rem !important;
      font-family: "CascadiaMono" !important;
      transition: none;
    }
  }
</style>