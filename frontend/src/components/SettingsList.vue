<script setup>
import { onMounted, onBeforeUnmount, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

const { push } = useRouter()
const outside = ref(null)
const gridHeight = ref( '' )
const mediaQueryList = window.matchMedia( '( orientation: portrait )' )

if ( mediaQueryList.matches ) {
  gridHeight.value = '140px'
} else {
  gridHeight.value = '200px'
}

const settingsList = reactive([
  { title: '出站提供者', name: 'proxyProvidersList' },
  { title: '出站', name: 'outboundsList' },
  { title: '规则提供者', name: 'none' },
  { title: '路由', name: 'none' },
  { title: 'DNS', name: 'dns' },
  { title: '模块设置', name: 'mahoConfig' },
  { title: '入站', name: 'none' },
  { title: '实验性功能', name: 'none' },
  { title: '核心日志', name: 'log' },
  { title: '内置 NTP', name: 'ntp' },
])

const pushRouter = name => {
  switch( name ) {
    case 'none': {
      alert( '前方正在施工 喵' )
      break
    }
    default: {
      push( { name } )
    }
  }
}

const handler = () => {
  setTimeout(() => {
    const outWidth = outside.value.firstElementChild.clientWidth
    gridHeight.value = `${outWidth + 20}px`
  }, 300 )
}

window.addEventListener( 'resize', handler )
mediaQueryList.addEventListener( 'change', handler )

onMounted( () => {
  const outWidth = outside.value.firstElementChild.clientWidth
  gridHeight.value = `${outWidth + 20}px`
})

onBeforeUnmount( () => {
  window.removeEventListener( 'resize', handler )
  mediaQueryList.removeEventListener( 'change', handler )
})

</script>

<template>
<div class="otitle">设置</div>
<div class="inner" ref="outside">
  <div class="list" v-for="i in settingsList" @click="pushRouter( i.name )" :key="i.name">
    <div class="name">{{i.title}}</div>
  </div>
</div>
<div class="footbar">
  <button @click="push( { path: '/' } )">&nbsp;返回&nbsp;</button>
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
  @media screen and ( orientation: portrait ) and ( max-width: 500px ) {
    grid-template-columns: 1fr 1fr;
    gap: 4vh;
  }
  @media screen and ( orientation: portrait ) and ( max-width: 300px ) {
    grid-template-columns: 1fr;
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