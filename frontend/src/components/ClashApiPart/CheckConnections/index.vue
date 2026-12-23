<script setup>
import { reactive, ref, watch } from 'vue'

import { connectionsObj } from '../../ClashWS.js'
import { deleteAllConnections } from '../CommonFunction.js'

import ConnectionItem from './ConnectionItem.vue'

const status = ref( true )
const filter = ref( '' )
const running = ref( true )
const onConnections = reactive([])
const offConnections = reactive([])
const showOns = () => { status.value = true }
const showOffs = () => { status.value = false }

for ( const id of Object.keys( connectionsObj ) ) {
  const obj = connectionsObj[ id ]
  const { alive } = obj
  if ( alive ) {
    onConnections.push( id )
  } else {
    offConnections.push( id )
  }
}

const filteThese = ( obj, f ) => {
  const { net, process, host, dIP, dPort, sIP, sPort, inbound, chains, rule } = obj
  return f === '' ||
        chains[ 0 ].indexOf( f ) > -1 ||
        inbound.indexOf( f ) > -1 ||
        net.indexOf( f ) > -1 ||
        dIP.indexOf( f ) > -1 ||
        dPort.indexOf( f ) > -1 ||
        host.indexOf( f ) > -1 ||
        sIP.indexOf( f ) > -1 ||
        sPort.indexOf( f ) > -1 ||
        rule.indexOf( f ) > -1 ||
        process.indexOf( f ) > -1
}

watch( connectionsObj, () => {
  if ( running.value ) {
    onConnections.length = 0
    offConnections.length = 0
    for ( const id of Object.keys( connectionsObj ) ) {
      const obj = connectionsObj[ id ]
      const { alive } = obj
      if ( ! filteThese( obj, filter.value.toLowerCase() ) ) continue
      if ( alive ) {
        onConnections.push( id )
      } else {
        offConnections.push( id )
      }
    }
  }
})

let lastStatus = true
const pause = () => { running.value = false }
const start = () => { running.value = true }

const clear = () => deleteAllConnections().then( () => { for ( const id of onConnections ) connectionsObj[ id ].alive = false } )

document.addEventListener( 'visibilitychange', () => {
  if ( document.visibilityState === 'hidden' ) {
    lastStatus = running.value
    if ( running.value === true ) pause()
  } else if ( lastStatus ) {
    start()
  }
} )

</script>

<template>
<div class="inner">
  <div class="header-part">
    <div class="status">
      <div :class="{ on: status }" @click="showOns">活跃连接&nbsp;·&nbsp;{{ onConnections.length }}</div>
      &nbsp;
      <div :class="{ on: ! status }" @click="showOffs">完成连接&nbsp;·&nbsp;{{ offConnections.length }}</div>
    </div>
    <div class="filter"><input type="text" placeholder="过滤一下" v-model="filter"></div>
  </div>
  <div class="connections">
    <ConnectionItem v-show="status" v-for="i in onConnections" :connection="connectionsObj[ i ]" :key="i"/>
    <ConnectionItem v-show="! status" v-for="i in offConnections" :connection="connectionsObj[ i ]" :key="i"/>
  </div>
</div>
<div class="footbar">
  <div class="pause-start-clear">
    <div class="pause" v-if="running" @click="pause">
      <svg viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" width="20" height="20">
        <path d="M319.618435 145.655358c-30.518061 0-55.258535 24.740474-55.258535 55.258535l0 622.170169c0 30.518061 24.740474 55.258535 55.258535 55.258535s55.258535-24.740474 55.258535-55.258535l0-622.170169C374.876969 170.395832 350.136495 145.655358 319.618435 145.655358z" p-id="2628"></path><path d="M704.381565 145.655358c-30.518061 0-55.258535 24.740474-55.258535 55.258535l0 622.170169c0 30.518061 24.740474 55.258535 55.258535 55.258535s55.258535-24.740474 55.258535-55.258535l0-622.170169C759.6401 170.395832 734.899626 145.655358 704.381565 145.655358z"></path>
      </svg>
    </div>
    <div class="start" v-else @click="start">
      <svg viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" width="20" height="20">
        <path d="M204.672 204.8l0.576-9.024a76.8 76.8 0 0 1 114.624-57.472l2.688 1.6 464.64 309.888a78.08 78.08 0 0 1-1.472 126.72l-462.08 306.816c-12.224 8.448-26.88 13.184-42.176 12.608-42.24-1.536-76.8-34.56-76.8-76.8V204.8z"></path>
      </svg>
    </div>
    &nbsp;
    &nbsp;
    &nbsp;
    &nbsp;
    <div class="clear" @click="clear">
      <svg viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" width="20" height="20">
        <path d="M857.6 281.6h-192V217.6A92.928 92.928 0 0 0 569.6 128H454.4a92.928 92.928 0 0 0-96 89.472V281.6h-192a38.4 38.4 0 1 0 0 76.8h38.4v422.4A115.2 115.2 0 0 0 320 896h384a115.2 115.2 0 0 0 115.2-115.2V358.4h38.4a38.4 38.4 0 0 0 0-76.8zM435.2 217.6c0-6.144 8.064-12.672 19.2-12.672h115.2c11.136 0 19.2 6.528 19.2 12.672V281.6H435.2V217.536z m307.2 563.264a38.4 38.4 0 0 1-38.4 38.4H320a38.4 38.4 0 0 1-38.4-38.4V358.4h460.8v422.4z"></path>
        <path d="M416 704c8.512 0 16.64-4.48 22.656-12.48A50.752 50.752 0 0 0 448 661.312V490.688a50.752 50.752 0 0 0-9.344-30.208A28.608 28.608 0 0 0 416 448c-8.512 0-16.64 4.48-22.656 12.48A50.752 50.752 0 0 0 384 490.688v170.624c0 11.328 3.392 22.208 9.344 30.208 6.016 8 14.144 12.48 22.656 12.48zM608 704c8.512 0 16.64-4.48 22.656-12.48a50.752 50.752 0 0 0 9.344-30.208V490.688a50.752 50.752 0 0 0-9.344-30.208A28.608 28.608 0 0 0 608 448c-8.512 0-16.64 4.48-22.656 12.48A50.752 50.752 0 0 0 576 490.688v170.624c0 11.328 3.392 22.208 9.344 30.208 6.016 8 14.144 12.48 22.656 12.48z"></path>
      </svg>
    </div>
  </div>
  <button @click="$router.push( { name: 'index' } )">&nbsp;返回&nbsp;</button>
</div>
</template>

<style scoped lang="less">
.inner {
  width: 100%;
  overflow-y: overlay;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: center;
  margin-top: -20px;
  &::-webkit-scrollbar {
    width: 3px;
    background-color: transparent;
  }
  &::-webkit-scrollbar-button {
    display: none;
  }
  &::-webkit-scrollbar-track {
    background-color: transparent;
  }
  &::-webkit-scrollbar-thumb {
    background: transparent;
    border-radius: 3px;
  }
  &:hover{
    &::-webkit-scrollbar-thumb {
      background: #aaa5;
      border-radius: 3px;
    }
  }
  .header-part {
    width: calc( 100vw - 14vw );
    position: sticky;
    top: 0;
    backdrop-filter: blur( 10px );
    padding: 20px 10px;
    z-index: 2;
    @media screen and ( orientation: portrait ) {
      width: calc( 100vw - 12vh );
    }
    .status {
      display: flex;
      justify-content: flex-start;
      align-items: center;
      margin-bottom: 10px;
      div {
        cursor: pointer;
        color: var( --main-color );
        font-weight: bold;
        padding: 5px 0.7em;
        border: 3px solid;
        border-color: transparent;
        border-radius: 1.5em;
        &.on {
          border-color: var( --main-color );
        }
        &:hover {
          color: var( --focus-color );
          border-color: var( --focus-color );
        }
      }
    }
    .filter {
      width: 100%;
      input[type="text"] {
        width: 100%;
      }
    }
  }
  .connections {
    width: 100%;
    height: 100%;
    display: grid;
    grid-template-columns: 1fr 1fr;
    grid-auto-rows: min-content;
    gap: 2vw;
    padding: 0 10px;
    @media screen and ( orientation: portrait ) {
      gap: 2vh;
    }
    @media screen and ( orientation: portrait ) and ( max-width: 600px ) {
      grid-template-columns: 1fr;
    }
  }
}
.footbar {
  justify-content: space-between;
  .pause-start-clear {
    display: flex;
    justify-content: flex-start;
    align-items: center;
    &>div {
      cursor: pointer;
      fill: var( --main-color );
      &:hover {
        fill: var( --focus-color );
      }
    }
  }
}
</style>