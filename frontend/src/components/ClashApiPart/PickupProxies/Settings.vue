<script setup>
import { computed } from 'vue'
import { clashMode, changeClashMode, nodeTestSettings, displaySettings } from '../CommonFunction.js'
const { group } = displaySettings
let config = nodeTestSettings
if ( group !== '' ) config = nodeTestSettings.groups[ group ]
const cancel = item => { config[ item ] = '' }
const placeholder = computed( () => group !== '' ? '置空将使用全局配置' : '' )
</script>

<template>
<div class="settings" @click.stop="">
  <div class="item">
    <label for="testUrl">出站延迟测试地址：</label>
    <input type="text" name="testUrl" id="testUrl" v-model.lazy="config.testUrl" :placeholder="placeholder">
    <div class="cacel-it" @click="cancel( 'testUrl' )">
      <svg t="1681556201351" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg">
        <path d="M512 0C230.4 0 0 230.4 0 512s230.4 512 512 512c281.6 0 512-230.4 512-512S793.6 0 512 0zM512 938.666334C273.066334 938.666334 85.333666 750.933666 85.333666 512S273.066334 85.333666 512 85.333666 938.666334 273.066334 938.666334 512 750.933666 938.666334 512 938.666334zM725.333666 298.666334c-17.066334-17.066334-42.667333-17.066334-59.733666 0L512 452.266334l-153.6-153.6c-17.066334-17.066334-42.666334-17.066334-59.732667 0-17.066334 17.066334-17.066334 42.666334 0 59.732667L452.266334 512l-153.6 153.6c-17.066334 17.066334-17.066334 42.667333 0 59.733666 17.066334 17.066334 42.666334 17.066334 59.732667 0L512 571.732667l153.6 153.600999c17.066334 17.066334 42.667333 17.066334 59.733666 0s17.066334-42.667333 0-59.733666L571.732667 512l153.600999-153.6C742.4 341.333666 742.4 315.733666 725.333666 298.666334z"></path>
      </svg>
    </div>
  </div>
  <template v-if="displaySettings.group === ''">
    <div class="item">
      <label for="directTestUrl">直连出站延迟测试地址：</label>
      <input type="text" name="directTestUrl" id="directTestUrl" v-model.lazy="config.directTestUrl">
      <div class="cacel-it">
        <svg t="1681556201351" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" @click="cancel( 'directTestUrl' )">
          <path d="M512 0C230.4 0 0 230.4 0 512s230.4 512 512 512c281.6 0 512-230.4 512-512S793.6 0 512 0zM512 938.666334C273.066334 938.666334 85.333666 750.933666 85.333666 512S273.066334 85.333666 512 85.333666 938.666334 273.066334 938.666334 512 750.933666 938.666334 512 938.666334zM725.333666 298.666334c-17.066334-17.066334-42.667333-17.066334-59.733666 0L512 452.266334l-153.6-153.6c-17.066334-17.066334-42.666334-17.066334-59.732667 0-17.066334 17.066334-17.066334 42.666334 0 59.732667L452.266334 512l-153.6 153.6c-17.066334 17.066334-17.066334 42.667333 0 59.733666 17.066334 17.066334 42.666334 17.066334 59.732667 0L512 571.732667l153.6 153.600999c17.066334 17.066334 42.667333 17.066334 59.733666 0s17.066334-42.667333 0-59.733666L571.732667 512l153.600999-153.6C742.4 341.333666 742.4 315.733666 725.333666 298.666334z"></path>
        </svg>
      </div>
    </div>
    <div class="item">
      <label for="clashMode">切换路由模式：</label>
      <select id="clashMode" v-model="clashMode.mode" name="clashMode" @change="changeClashMode">
        <option v-for="i of clashMode.modes" :value="i">{{ i }}</option>
      </select>
    </div>
  </template>
  <div class="item">
    <label for="orderBy">出站排序：</label>
    <select id="orderBy" v-model="config.orderBy" name="orderBy">
      <option value="" v-if="displaySettings.group !== ''">跟随全局设置</option>
      <option value="config">配置文件顺序</option>
      <option value="delay-up">延迟从低到高</option>
      <option value="delay-down">延迟从高到低</option>
    </select>
  </div>
  <div class="item">
    <label for="hideNoDelay">是否隐藏无法使用的出站：</label>
    <input v-if="displaySettings.group === ''" type="checkbox" name="hideNoDelay" id="hideNoDelay" v-model="config.hideNoDelay">
    <select v-else name="hideNoDelay" id="hideNoDelay" v-model="config.hideNoDelay">
      <option value="">跟随全局设置</option>
      <option :value="true">隐藏</option>
      <option :value="false">显示</option>
    </select>
  </div>
  <template v-if="displaySettings.group === ''">
    <div class="item">
      <label for="marquee">测试跑马灯：</label>
      <input type="checkbox" name="marquee" id="marquee" v-model="config.marquee">
    </div>
    <div class="item">
      <label for="maxLength">出站延迟测试并发数：</label>
      <input type="text" name="maxLength" id="maxLength" v-model.number="config.maxLength" placeholder="默认值：20">
    </div>
  </template>
</div>
</template>

<style scoped lang="less">
.settings {
  width: 80vw;
  background-color: #fff;
  border-radius: 3vw;
  border-style: none;
  box-shadow: 0 0 3vw 1vw var( --main-color-aa );
  padding: 3vw;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 2vw;
  z-index: 4;
  @media (prefers-color-scheme: dark) {
    background-color: #000;
  }
  @media screen and ( orientation: portrait ) {
    box-shadow: 0 0 3vh 1vh var( --main-color-aa );
    border-radius: 3vh;
    padding: 3vh;
    grid-template-columns: 1fr;
    gap: 2vh;
  }
  .item {
    position: relative;
    width: 100%;
    @media screen and ( orientation: portrait ) {
      label {
        width: 100%;
      }
      input[type="text"],
      select {
        width: 100%;
      }
      &:has(input[type="text"], select) {
        flex-direction: column;
      }
    }
    input[type="text"]:focus {
      padding-right: 15px;
    }
    .cacel-it {
      position: absolute;
      width: 0;
      height: 1.5em;
      display: flex;
      justify-content: center;
      align-items: center;
      cursor: pointer;
      overflow-x: hidden;
      right: 0;
      bottom: 0;
      svg {
        width: 100%;
        height: 100%;
        fill: var( --main-color )
      }
      &:hover {
        svg {
          fill: var( --focus-color )
        }
      }
    }
    &:has(input[type="text"]:focus) {
      .cacel-it {
        width: 10px;
      }
    }
  }
}
</style>