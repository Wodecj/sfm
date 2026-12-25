<script setup>
import { onBeforeUnmount, onMounted, ref, reactive, computed } from 'vue'
import { useRouter } from 'vue-router'
import pfetch from 'pfetch'

import { socketState, startWS, stopWS, connections, mem, upDiff, downDiff } from '../ClashWS.js'
import { CommonChecker } from '../FetchErrorChecker.js'
import { unitConversion } from '../UnitConversion.js'
import QuickNodeSelector from './QuickNodeSelector.vue'

const nfetch = new pfetch( { baseUrl: '/api/', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const showSpeed = ref( window.localStorage.getItem( 'showSpeed' ) === 'true' )
const showQuickNodes = ref( window.localStorage.getItem( 'showQuickNodes' ) !== 'false' )
const { push } = useRouter()
let abortFlag = false
let pollTimer = null
let onVis = null
let onToggleQuick = null
const singBoxStatus = reactive({
  status: '正在初始化',
  pid: null,
  workMode: '',
  apMode: false,
  port: 0,
  secret: '',
  tls: false,
  sni: '',
  cpu: 0
})
let lastStatus = {
  status: '',
  pid: null,
  workMode: '',
  apMode: false,
  port: 0,
  secret: '',
  tls: false,
  sni: '',
  cpu: 0
}

const memory = computed(() => unitConversion( mem.value ) )
const up = computed(() => unitConversion( upDiff.value ))
const down = computed(() => unitConversion( downDiff.value ))

const checkThem = ( objA, objB ) => {
  for ( const key of Object.keys( objA ) ) if ( objA[ key ] !== objB[ key ] ) return false
  return true
}

const changeThem = ( objA, objB ) => {
  for ( const key of Object.keys( objA ) ) {
    if ( objA[ key ] === objB[ key ] ) continue
    objB[ key ] = objA[ key ]
  }
  return false
}

const setNotWorkingStatus = () => {
  singBoxStatus.pid = null
  singBoxStatus.workMode = ''
  singBoxStatus.apMode = false
  singBoxStatus.port = 0
  singBoxStatus.secret = ''
  singBoxStatus.tls = false
  singBoxStatus.sni = ''
  singBoxStatus.cpu = 0
}

const controller = async method => {
  switch( method ) {
  case 'start':
    singBoxStatus.status = '正在启动'
    break
  case 'stop':
    stopWS()
    singBoxStatus.status = '已关闭'
    break
  case 'restart':
    stopWS()
    singBoxStatus.status = '正在重启'
    break
  }
  return nfetch.post( 'kernel', { method } )
  .catch( () => { lastStatus = { status: '', pid: null, workMode: '', apMode: false, port: 0, secret: '', tls: false, sni: '', cpu: 0 } } )
}

onMounted( () => {
  const schedule = ( fn, ms ) => {
    if ( abortFlag ) return
    clearTimeout( pollTimer )
    const wait = document.visibilityState === 'hidden' ? Math.max( ms, 10000 ) : ms
    pollTimer = setTimeout( fn, wait )
  }
  const intervalFunc = () => {
    if ( abortFlag ) return
    return nfetch.get( 'kernel' )
    .then( ({ data }) => {
      const { status, port, secret, tls = false, sni = '' } = data
      if ( status !== 'working' ) return data
      if ( ! socketState ) startWS( port, secret, tls, sni )
      return data
    }, e => CommonChecker( e, push ) )
    .then( ({ status, pid, workMode, apMode, port, secret, tls = false, sni = '', cpu }) => {
      if ( checkThem( lastStatus, { status, pid, workMode, apMode, port, secret, tls, sni, cpu } ) ) return false
      lastStatus = { status, pid, workMode, apMode, port, secret, tls, sni, cpu }
      if ( status === 'working' ) {
        singBoxStatus.status = '正在工作'
        return changeThem( { pid, workMode, apMode, port, secret, tls, sni, cpu }, singBoxStatus )
      }
      switch( status ) {
      case 'starting':
        singBoxStatus.status = '正在开启'
        break
      case 'stopped':
        singBoxStatus.status = '已关闭'
        break
      case 'stopping':
        singBoxStatus.status = '正在关闭'
        break
      case 'restarting':
        singBoxStatus.status = '正在重启'
        break
      }
      return true
    } )
    .then( needSet => needSet && setNotWorkingStatus() )
    .then( () => schedule( intervalFunc, 1000 ) )
    .catch( () => {
      singBoxStatus.status = '失去控制'
      setNotWorkingStatus()
      intervallFunc()
    } )
  }
  let intervallFunc = () => {
    if ( abortFlag ) return
    nfetch.head( '' )
    .then( intervalFunc, e => CommonChecker( e, push ) )
    .catch( () => schedule( intervallFunc, 500 ) )
  }
  onVis = () => {
    if ( document.visibilityState === 'visible' && ! abortFlag ) {
      clearTimeout( pollTimer )
      intervalFunc()
    }
  }
  onToggleQuick = () => {
    showQuickNodes.value = window.localStorage.getItem( 'showQuickNodes' ) !== 'false'
  }
  window.addEventListener( 'sfm-quick-nodes-toggle', onToggleQuick )
  window.addEventListener( 'storage', onToggleQuick )
  document.addEventListener( 'visibilitychange', onVis )
  intervallFunc()
} )

onBeforeUnmount( () => {
  abortFlag = true
  clearTimeout( pollTimer )
  if ( onVis ) document.removeEventListener( 'visibilitychange', onVis )
  if ( onToggleQuick ) {
    window.removeEventListener( 'sfm-quick-nodes-toggle', onToggleQuick )
    window.removeEventListener( 'storage', onToggleQuick )
  }
} )

</script>

<template>
  <div class="outside">
    <div class="img_box"><img src="/maho.gif" alt=""></div>
    <div class="center-col">
      <div class="statusbar">
        <p>核心{{singBoxStatus.status}}喵</p>
        <template v-if="singBoxStatus.status === '正在工作'">
          <p>代理方案：{{singBoxStatus.workMode}}</p>
          <p>核心内存占用：{{memory}}</p>
          <p v-show="singBoxStatus.cpu !== ''">核心 CPU 占用率：{{singBoxStatus.cpu}}%</p>
          <p v-show="showSpeed">
            <span>↑ {{up}}/s</span>
            <span class="transparent">喵</span>
            <span>↓ {{down}}/s</span>
          </p>
          <p>活跃连接数：{{connections}}</p>
          <p v-show="singBoxStatus.apMode === true">热点模式已开启</p>
        </template>
      </div>
      <QuickNodeSelector
        v-if="showQuickNodes && singBoxStatus.status === '正在工作' && singBoxStatus.port > 0"
        :port="singBoxStatus.port"
        :secret="singBoxStatus.secret"
        :tls="singBoxStatus.tls"
        :sni="singBoxStatus.sni"
      />
    </div>
    <div class="controller">
      <button v-if="singBoxStatus.status === '正在工作'" @click="controller( 'stop' )">关闭核心</button>
      <button v-if="singBoxStatus.status === '正在工作'" @click="controller( 'restart' )">重启核心</button>
      <button v-if="singBoxStatus.status === '正在工作'" @click="push( { name: 'pickupProxies' } )">操作核心</button>
      <button v-if="singBoxStatus.status === '已关闭'" @click="controller( 'start' )">启动核心</button>
    </div>
  </div>
</template>

<style scoped lang="less">
.outside {
  width: 100%;
  border-radius: 3vw;
  border-style: none;
  box-shadow: 0 0 3vw 1vw var( --main-color-aa );
  padding: 3vw;
  display: grid;
  grid-template-columns: 1fr 1.5fr 1fr;
  gap: 2vw;
  min-height: 35vw;
  @media screen and ( orientation: portrait ) {
    box-shadow: 0 0 3vh 1vh var( --main-color-aa );
    min-height: 60vh;
    grid-template-columns: 1fr;
    border-radius: 3vh;
    padding: 2.5vh 3vh;
  }
  &:hover {
    box-shadow: 0 0 3vw 1vw var( --focus-color-aa );
    @media screen and ( orientation: portrait ) {
      box-shadow: 0 0 3vh 1vh var( --focus-color-aa );
    }
  }
  .center-col {
    width: 100%;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
  }
  .statusbar {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    @media screen and ( orientation: portrait ) {
      justify-content: space-between;
    }
    p {
      font-size: 1.1em;
      margin: 1em;
      @media screen and ( orientation: portrait ) {
        margin: 0.5em;
      }
      .transparent {
        color: transparent;
      }
    }
  }
  .controller {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    @media screen and ( orientation: portrait ) {
      width: 100%;
      flex-direction: row;
      justify-content: space-around;
    }
    button {
      display: block;
      min-width: 6em;
      width: 8vw;
      height: 4vw;
      margin: 1vw;
      border-radius: 1.5vw;
      font-size: 1em;
      font-weight: bold;
      color: var( --main-color );
      border-style: none;
      cursor: pointer;
      box-shadow: 0 0 0.8vw 0.5vw var( --main-color-aa );
      &:hover {
        box-shadow: 0 0 0.8vw 0.5vw var( --focus-color-aa );
        color: var( --focus-color );
      }
      @media screen and ( orientation: portrait ) {
        margin: 2vw;
        width: 5em;
        height: auto;
        min-height: 3em;
        min-width: 0;
      }
    }
  }
  .img_box {
    width: 100%;
    display: flex;
    justify-content: center;
    align-items: center;
    img {
      max-height: 20vw;
      @media screen and ( orientation: portrait ) {
        max-height: 20vh;
        max-width: 80%;
      }
    }
  }
}
</style>