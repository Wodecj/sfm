<script setup>
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import pfetch from 'pfetch'

import { CommonChecker } from './FetchErrorChecker.js'

const nfetch = new pfetch( { baseUrl: '/api/box/outbounds', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const { push } = useRouter()
const OutboundsArr = reactive([])
const backOrder = []
const outside = ref(null)
const gridHeight = ref( '' )
const mediaQueryList = window.matchMedia( '( orientation: portrait )' )
const classObj = reactive({
  inner: true,
  editMode: false
})
const clickable = ref( true )

if ( mediaQueryList.matches ) {
  gridHeight.value = '140px'
} else {
  gridHeight.value = '200px'
}

const formattedType = ( type = '' ) => {
  let result = type
  switch( type ) {
    case 'selector': {
      result = '手动选择'
      break
    }
    case 'urltest': {
      result = '自动选择'
      break
    }
  }
  return result
}

const move = ( index = 1, direction = 'up' || 'down' ) => {
  try {
    const temp = OutboundsArr[ index ]
    switch( direction ) {
      case 'up': {
        if ( index === 0 ) throw( '已经是最前一个了' )
        OutboundsArr[ index ] = OutboundsArr[ index - 1 ]
        OutboundsArr[ index - 1 ] = temp
        break
      }
      case 'down':
        if ( index === OutboundsArr.length - 1 ) throw( '已经是最后一个了' )
        OutboundsArr[ index ] = OutboundsArr[ index + 1 ]
        OutboundsArr[ index + 1 ] = temp
        break
    }
  }
  catch( e ) {
    alert( `${e} 喵` )
  }
}

const startEdit = () => {
  backOrder.length = 0
  for ( const o of OutboundsArr ) { backOrder.push( o ) }
  classObj.editMode = true
}

const cancelEdit = () => {
  OutboundsArr.length = 0
  for ( const o of backOrder ) { OutboundsArr.push( o ) }
  backOrder.length = 0
  classObj.editMode = false
}

const initalize = () => nfetch.get( '' )
.then( ({ data }) => {
  classObj.editMode = false
  backOrder.length = 0
  OutboundsArr.length = 0
  for ( const o of data ) OutboundsArr.push( o )
}, e => CommonChecker( e, push ) )
.catch( e => {
  alert( `出站列表获取失败，原因是：${e}` )
  push( '/settings' )
} )

const submit = ({ target }) => {
  if ( ! clickable.value ) return
  const lastText = target.innerText
  clickable.value = false
  target.innerText = '...'
  target.style.cursor = 'auto'
  const order = OutboundsArr.map( ({ tag }) => tag )
  return nfetch.patch( '', { order } ).then( () => {
    alert( '提交成功 喵' )
    initalize()
  }, e => CommonChecker( e, push ) )
  .catch( e => {
    cancelEdit()
    alert( `排序结果提交失败，原因是：${e}` )
  } )
  .finally( () => {
    clickable.value = true
    target.innerText = lastText
    target.style = ''
  } )
}

const handler = () => setTimeout( () => {
  const outWidth = outside.value.firstElementChild.clientWidth
  gridHeight.value = `${outWidth + 20}px`
}, 300 )

window.addEventListener( 'resize', handler )
mediaQueryList.addEventListener( 'change', handler )

onMounted( () => {
  const outWidth = outside.value.firstElementChild.clientWidth
  gridHeight.value = `${outWidth + 20}px`
} )

onBeforeUnmount( () => {
  window.removeEventListener( 'resize', handler )
  mediaQueryList.removeEventListener( 'change', handler )
} )

await initalize()

</script>

<template>
<div class="otitle">出站</div>
<div :class="classObj" ref="outside">
  <div class="list" v-for="( i, index ) in OutboundsArr" @click="classObj.editMode === false && push( { name: 'outboundDetail', params: { id: index } } )" :key="i.tag">
    <div class="name">{{i.tag}}</div>
    <template v-if="classObj.editMode === false">
      <div class="type">{{formattedType( i.type )}}</div>
      <div class="type">{{i.enabled === false ? '未' : '已'}}启用</div>
    </template>
    <div class="edit" v-else>
      <button v-show="index > 0" @click="move( index, 'up' )">←</button>
      <button v-show="index < OutboundsArr.length - 1" @click="move( index, 'down' )">→</button>
    </div>
  </div>
  <div class="list new" v-if="classObj.editMode === false"><div class="name" @click="push( { name: 'outboundDetail', params: { id: 'add' } } )">+</div></div>
</div>
<div class="footbar">
  <template v-if="classObj.editMode === false">
    <button @click="startEdit">&nbsp;排序&nbsp;</button>
    <button @click="push( { name: 'settings' } )">&nbsp;返回&nbsp;</button>        
  </template>
  <template v-else>
    <button @click="submit( $event )">&nbsp;提交&nbsp;</button>
    <button @click="cancelEdit" v-show="clickable === true">&nbsp;取消&nbsp;</button>
  </template>
</div>
</template>

<style scoped lang="less">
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
    .type {
      display: flex;
      justify-content: center;
      align-items: center;
    }
    &.new {
      font-size: 3em;
    }
  }
  &.editMode {
    grid-template-columns: 1fr;
    grid-auto-rows: calc( 3vw + 3em );
    gap: 2vw;
    @media screen and ( orientation: portrait ) {
      grid-auto-rows: calc( 3vh + 3em );
      gap: 2vh;
    }
    .list {
      height: auto;
      cursor: auto;
      grid-template-columns: 1fr 1fr;
      padding: 2vw 0;
      border-radius: 2vw;
      @media screen and ( orientation: portrait ) {
        padding: 0 0;
        border-radius: 2vh;
      }
      .edit {
        display: flex;
        justify-content: center;
        align-items: center;
        button {
          border: none;
          font-size: 2em;
          width: 1.3em;
          height: 1.3em;
          color: var( --main-color );
          margin: 0 1vw;
          rotate: 90deg;
          cursor: pointer;
          border-radius: 1vw;
          box-shadow: 0 0 1vw 0.4vw var( --main-color-aa );
          &:hover {
            color: var( --focus-color );
            box-shadow: 0 0 1vw 0.4vw var( --focus-color-aa );
          }
          @media screen and ( orientation: portrait ) {
            border-radius: 1vh;
            font-size: 1.5em;
            margin: 0 1vh;
            rotate: 90deg;
            box-shadow: 0 0 1vh 0.4vh var( --main-color-aa );
            &:hover {
              box-shadow: 0 0 1vh 0.4vh var( --focus-color-aa );
            }
          }
        }
      }
    }
  }
}
</style>