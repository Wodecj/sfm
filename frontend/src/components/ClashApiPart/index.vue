<script setup>
import { computed, onMounted, reactive, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import pfetch from 'pfetch'

import { CommonChecker } from '../FetchErrorChecker.js'
import { startWS, socketState } from '../ClashWS.js'
import {
  refreshDelay,
  initialStatus,
  initialization,
  clearUpReactives,
  getCurrentClashMode,
  parseProxiesAndProviders,
  setBaseUrlandAuthorization,
} from './CommonFunction.js'

initialization()
const nfetch = new pfetch( { baseUrl: '/api/kernel', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const route = useRoute()
const { push } = useRouter()
const components = {
  pickupProxies: '出站设置',
  displayProviders: '出站提供者',
  displayDnsRules: 'DNS 规则',
  displayRouteRules: '路由规则',
  checkConnections: '连接情况',
}
const keysArr = Object.keys( components )
const title = computed( () => components[ route.name ] )
const index = computed( () => keysArr.findIndex( n => n === route.name ) )
const isFirst = computed(() => index.value === 0 )
const isLast = computed(() => index.value === keysArr.length - 1 )
const prev = () => { if ( ! isFirst.value ) push( { name: keysArr[ index.value - 1 ] } ) }
const next = () => { if ( ! isLast.value ) push( { name: keysArr[ index.value + 1 ] } ) }

const { status, port, secret, tls = false, sni = '' } = await nfetch.get( '' )
.then( ({ data }) => data, e => CommonChecker( e, push ) )
.catch( () => {
  alert( '核心已停止工作 喵' )
  push( '/index' )
} )

if ( status !== 'working' ) {
  alert( '核心已停止工作 喵' )
  push( '/index' )
}
await nfetch.get( '/api/proxies' ).then( r => parseProxiesAndProviders( r.data ) )
let scheme = 'http'
let host = location.hostname
if ( tls === true ) {
  scheme = 'https'
  if ( sni !== '' ) host = sni
}
await setBaseUrlandAuthorization( `${scheme}://${host}:${port}`, secret )
await getCurrentClashMode()
await refreshDelay()
initialStatus.status = false
if ( ! socketState ) startWS( port, secret, tls, sni )

onMounted(() => {
  const node = document.getElementById( 'clash_outside' )
  const touchIt = {
    startX: 0,
    startY: 0,
    startTime: 0,
  }
  node.addEventListener( 'touchstart', e => {
    touchIt.startX = e.touches[ 0 ].screenX
    touchIt.startY = e.touches[ 0 ].screenY
    touchIt.startTime = new Date().getTime()
  } )
  node.addEventListener( 'touchend', e => {
    const { innerHeight: height, innerWidth: width } = window
    const { startX, startY, startTime } = touchIt
    const endX = e.changedTouches[ 0 ].screenX
    const endY = e.changedTouches[ 0 ].screenY
    const stopTime = new Date().getTime()
    const moveDistanceX = width < 500 ? ( endX - startX ) / 400 * width : ( endX - startX )
    const moveDistanceY = height < 1000 ? ( endY - startY ) / 600 * height : ( endY - startY )
    const duration = stopTime - startTime
    if (
      duration >= 80 &&
      Math.abs( moveDistanceY ) < 100 &&
      Math.abs( moveDistanceX ) >= 80
    ) {
      if ( moveDistanceX < 0 ) {
        next()
      } else {
        prev()
      }
    }
  })
})

onBeforeUnmount( clearUpReactives )

</script>

<template>
<div class="outside" id="clash_outside">
  <div class="otitle">
    <span :class="{ arrow: true, transparent: isFirst }" @click="prev">&lt;</span>
    <span class="title">{{ title }}</span>
    <span :class="{ arrow: true, transparent: isLast }" @click="next">&gt;</span>
  </div>
  <router-view v-slot="{ Component, route }">
    <KeepAlive>
      <component :is="Component" :key="route.name" v-if="$route.meta.keepAlive"/>
    </KeepAlive>
  </router-view>
</div>
</template>

<style scoped lang="less">
.outside {
  width: 100%;
  border-radius: 3vw;
  border-style: none;
  box-shadow: 0 0 3vw 1vw var( --main-color-aa );
  padding: 3vw;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  align-items: center;
  @media screen and ( orientation: portrait ) {
    box-shadow: 0 0 3vh 1vh var( --main-color-aa );
    border-radius: 3vh;
    padding: 3vh;
  }
  &:hover {
    box-shadow: 0 0 3vw 1vw var( --focus-color-aa );
    @media screen and ( orientation: portrait ) {
      box-shadow: 0 0 3vh 1vh var( --focus-color-aa );
    }
  }
  .otitle {
    width: 100%;
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-weight: bold;
    color: var( --main-color );
    font-size: 2em;
    margin-bottom: 3vw;
    padding: 0 1vw;
    @media screen and ( orientation: portrait ) {
      margin-bottom: 3vh;
      padding: 0 1vh;
    }
    .arrow {
      cursor: pointer;
      &:hover {
        color: var( --focus-color )
      }
      &.transparent {
        cursor: default;
        color: transparent;
      }
    }
  }
  .inner {
    width: 100%;
    height: 100%;
    flex: 1 1 0;
    display: grid;
    padding: 0 1vw;
    @media screen and ( orientation: portrait ) {
      padding: 0 1vh;
    }
  }
  .footbar {
    width: 100%;
    display: flex;
    justify-content: flex-end;
    align-items: center;
    margin-top: 3vw;
    @media screen and ( orientation: portrait ) {
      margin-top: 3vh;
    }
    button {
      font-weight: bold;
      color: var( --main-color );
      border: none;
      font-size: 1.1em;
      cursor: pointer;
      padding: 0;
      &:hover {
        color: var( --focus-color );
      }
    }
  }
}
.item {
  width: 100%;
  display: flex;
  justify-content: flex-start;
  align-items: center;
  color: var( --main-color );
  font-weight: bold;
  &.textarea {
    grid-column: 1 / 3;
    height: auto;
    align-items: flex-start;
    @media screen and ( orientation: portrait ) {
      grid-column: 1/2;
    }
    .textarea-outside {
      width: 0;
      flex: 1 1 auto;
      position: relative;
      .text {
        width: 100%;
        min-height: 1.5em;
        color: transparent;
      }
      textarea {
        position: absolute;
        left: 0;
        top: 0;
        width: 100%;
        height: 100%;
      }
    }
  }
  &:hover {
    label {
      color: var( --focus-color );
    }
    input[type="text"],
    select {
      border-color: var( --focus-color );
    }
  }
  &:has(input[type="text"]:focus, select:focus) {
    label {
      color: var( --focus-color );
    }
  }
  &:has(input[type="radio"]) {
    label {
      cursor: pointer;
    }
  }
}
</style>