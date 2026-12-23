<script setup>
import { useRouter } from 'vue-router'
import { ref, onMounted } from 'vue'
import pfetch from 'pfetch'

const nfetch = new pfetch( { baseUrl: '/api' } )
const key = ref( '' )
const errMsg = ref( '' )
const { push } = useRouter()
const notRight = ref( false )

const setKey = () => nfetch.get( '', { headers: { authorization: key.value } } )
.then( () => {
  notRight.value = false
  window.localStorage.setItem( 'key', key.value )
  push( { path: '/' } )
} ).catch( ({ status, message, data }) => {
  if ( status === 401 || [ 'Invalid Authorization', 'Authorization Request' ].includes( data ) ) throw( '密钥校验失败' )
  let reason = message
  if ( typeof data === 'string' ) reason = data
  throw( `后端连接失败，原因是：${reason}` )
} )
.catch( e => {
  errMsg.value = e
  notRight.value = true
} )

onMounted(() => ( async () => {
  try {
    const key = window.localStorage.getItem( 'key' )
    await nfetch.get( '', { headers: { authorization: key } } )
    push( { path: '/' } )
  }
  catch( e ) {}
})())

</script>

<template>
  <div class="auth">
    <p class="notice">请输入模块 api 检验密钥</p>
    <p v-show="notRight" class="not-right">{{ errMsg }}</p>
    <input type="text" v-model="key" @keydown.enter="setKey">
  </div>
</template>

<style scoped lang="less">
.auth {
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: center;
  p {
    margin-bottom: 2vw;
    font-weight: bold;
    @media screen and ( orientation: portrait ) {
      margin-bottom: 2vh;
    }
  }
  .notice {
    color: var( --main-color );
  }
  .not-right {
    font-size: 1.2em;
    color: #ff0000;
  }
  input[type="text"] {
    flex: 0 0 auto;
    width: auto;
    min-width: 8em;
  }
  &:has(.notice:hover, .not-right:hover,input[type="text"]:hover) {
    .notice {
      color: var( --focus-color );
    }
    input[type="text"] {
      border-color: var( --focus-color );
    }
  }
  &:has(input[type="text"]:focus) {
    .notice {
      color: var( --focus-color );
    }
  }
}
</style>