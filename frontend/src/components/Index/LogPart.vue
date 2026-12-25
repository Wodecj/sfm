<script setup>
import { onMounted, onBeforeUnmount, reactive, nextTick } from 'vue'
import pfetch from 'pfetch'

const nfetch = new pfetch( { baseUrl: '/api/log/', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
let abortFlag = false
const logArr = reactive( [] )
let logTimeStamp = 0

const delay = timeout => new Promise( r => setTimeout( r, document.visibilityState === 'hidden' ? Math.max( timeout, 10000 ) : timeout ) )

const parseLog = async timestamp => {
  const { data: logs = [] } = await nfetch.get( 'details' )
  const oldIDSet = new Set( logArr.map( ({ id }) => id ) )
  const newIDSet = new Set([])
  for ( const log of logs ) {
    const { id } = log
    if ( ! oldIDSet.has( id ) ) logArr.push( log )
    newIDSet.add( id )
  }
  for ( let i = 0; i < logArr.length; i ++ ) if ( ! newIDSet.has( logArr[ i ].id ) ) logArr.splice( i, 1 )
  logTimeStamp = timestamp
  await nextTick()
  document.getElementById( 'logBox' ).scrollTop = document.getElementById( 'logBox' ).scrollHeight
}

onMounted(() => {
  const intervalFunc = async () => {
    if ( abortFlag ) return
    return nfetch.get( '' )
    .then( ({ data: lastTimeStamp }) => lastTimeStamp !== logTimeStamp ?  parseLog( lastTimeStamp ) : void 0 )
    .then( () => delay( 1000 ) )
    .then( intervalFunc )
    .catch( () => {
      logTimeStamp = 0
      return intervallFunc()
    } )
  }
  const intervallFunc = async () => {
    if ( abortFlag ) return
    return nfetch.head( '/api' )
    .then( intervalFunc, () => delay( 500 ).then( intervallFunc ) )
  }  
  intervallFunc()
})

onBeforeUnmount( () => { abortFlag = true } )

</script>

<template>
<div class="outside">
  <div class="logs" id="logBox">
    <p v-for="i in logArr" :key="i.id" >
      [{{i.time}}]
      <span :class="i.level">{{i.level}}</span>
      {{i.contents.join( ' ' )}}</p>
  </div>
</div>
</template>

<style scoped lang="less">
.outside {
  width: 100%;
  font-size: 0.9rem;
  border-radius: 3vw;
  border: none;
  box-shadow: 0 0 3vw 1vw var( --main-color-aa );
  padding: 3vw;
  height: 60vh;
  min-height: 35vw;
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
  .logs {
    width: 100%;
    height: 100%;
    overflow-y: scroll;
    scrollbar-width: none;
    scroll-behavior: smooth;
    &::-webkit-scrollbar {
      display: none;
    }
    @media screen and ( orientation: portrait ) {
      height: calc( 60vh - 6vh )
    }
    * {
      font-family: "CascadiaMono";
    }
    p {
      margin: 0.5em 0;
      @media screen and ( orientation: portrait ) {
        font-size: 0.9em;
      }
      span {
        display: inline-flex;
        justify-content: center;
        align-items: center;
        width: 4em;
        height: 1.5em;
        border-radius: 1.5em;
        font-weight: bold;
        color: #fff;
        &.info {
          background-color: var( --main-color );
        }
        &.warn {
          background-color: #ff9900;
        }
        &.err {
          background-color: #d42517;
        }
      }
    }
  }
}
</style>