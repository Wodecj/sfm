<script setup>
import { onMounted, reactive } from 'vue'
import pfetch from 'pfetch'
import dayjs from 'dayjs'

import { unitConversion } from '../UnitConversion.js'

const nfetch = new pfetch( { baseUrl: '/api/subs/infos', headers: { authorization: window.localStorage.getItem( 'key' ) } } )
const subInfos = reactive([])

const forceUpdate = async ( e = void 0, name = '' ) => {
  const lastText = e.target.innerText
  if ( window.getComputedStyle( e.target ).cursor === 'pointer' ) {
    e.target.innerText = '...'
    e.target.style.cursor = 'auto'
    try {
      await nfetch.post( '', { name } )
      e.target.innerText = '成功'
    }
    catch( err ) {
      e.target.innerText = '失败'
      const msg = typeof err === 'string' ? err : err?.message || err?.data || ''
      if ( msg ) alert( msg )
    }
    await getLatestSubInfos()
    await new Promise( r => setTimeout( r, 3000 ) )
    e.target.innerText = lastText
    e.target.style = ''
  }
}

const expireFormat = ( expire = 0, mode = 0 ) => {
  if( expire === 0 ) return '不限时'
  if ( mode === 1 ) return dayjs( expire ).format( 'YY.MM.DD' )
  return dayjs( expire ).format( 'YYYY.MM.DD' )
}

const httpWithInfo = ( sub = {} ) => {
  if ( sub.type === 'local' ) return false
  if ( sub.subInfo.check === false ) return false
  if ( sub.subInfo.support === false ) return false
  if ( sub.subInfo.info === void 0 ) return false
  if ( sub.subInfo.info.upload === void 0 ) return false
  if ( sub.subInfo.info.download === void 0 ) return false
  if ( sub.subInfo.info.total === void 0 ) return false
  if ( sub.subInfo.info.expire === void 0 ) return false
  if ( sub.subInfo.info.total === 0 ) return false
  return true
}

const noCheck = ( sub = {} ) => {
  if ( sub.type === 'local' ) return false
  if ( sub.subInfo.check === true ) return false
  return true
}

const getLatestSubInfos = async () => {
  try {
    const { data: { providers = [] } } = await nfetch.get( '' )
    subInfos.length = 0
    for ( const p of providers ) { subInfos.push( p ) }
  }
  catch( e ) {
    throw( e )
  }
}

const jumpPage = pageUrl => {
  if ( pageUrl !== void 0 ) {
    const a = document.createElement( 'a' )
    a.href = pageUrl
    a.target = '_blank'
    a.style.display = 'none'
    document.body.appendChild( a )
    a.click()
    document.body.removeChild( a )
  }
}

onMounted( getLatestSubInfos )

</script>

<template>
  <div class="outside">
    <div class="setting"><button @click="$router.push( { name: 'settings' } )">设置</button></div>
    <div v-if="subInfos.length === 0" >缺少出站提供者</div>
    <div v-else class="grid-outside">
      <div v-for="i in subInfos" class="inner" :key="i.name">
        <p :class="{ title: true, 'click-able': ( i.type === 'remote' && i.subInfo.pageUrl !== void 0 ) }" @click="jumpPage( i.type === 'local' ? i.subInfo.pageUrl : void 0 )">{{i.name}}</p>
        <div class="container">
          <p class="landscape">{{i.type === 'local' ? '本地文件' : '网络订阅'}}</p>
          <template v-if="httpWithInfo( i )">
            <p><span class="landscape">上传流量:</span><span class="portrait">↑</span>&nbsp;{{unitConversion( i.subInfo.info.upload )}}</p>
            <p><span class="landscape">下载流量:</span><span class="portrait">↓</span>&nbsp;{{unitConversion( i.subInfo.info.download )}}</p>
            <p><span class="landscape">流量总计:</span><span class="portrait">⇵</span>&nbsp;{{unitConversion( i.subInfo.info.upload + i.subInfo.info.download )}}</p>
            <p><span class="landscape">订阅总量:</span><span class="portrait" style="font-size: 1.3rem; line-height: 1rem;">◔</span>&nbsp;{{unitConversion( i.subInfo.info.total )}}</p>
            <p><span class="landscape">到期时间:&nbsp;{{expireFormat( i.subInfo.info.expire * 1000 )}}</span><span class="portrait">↹&nbsp;{{expireFormat( i.subInfo.info.expire * 1000, 1 )}}</span></p>
          </template>
          <template v-else>
            <p v-if="noCheck( i )">订阅信息查询已关闭</p>
            <p v-else>暂未获取到订阅信息</p>
            <p class="portrait" style="color: transparent">&nbsp;</p>
          </template>
          <p v-if="i.type === 'remote'"><span class="landscape">上次拉取时间:&nbsp;{{dayjs( i.subInfo.timeStamp ).format('MM.DD HH:mm')}}</span><span class="portrait">↺&nbsp;{{dayjs( i.subInfo.timeStamp ).format('HH:mm')}}</span></p>
          <p v-else style="color: transparent">&nbsp;</p>
        </div>
        <div class="downcontainer">
          <div class="total-part" v-if="httpWithInfo( i ) && i.subInfo.info.total !== 0"><div class="used-part" :style="{ 'width': `${( i.subInfo.info.upload + i.subInfo.info.download ) / i.subInfo.info.total * 100}%` }"></div></div>
          <div class="total-part none" v-else></div>
          <button @click="forceUpdate( $event, i.name )">拉取</button>
        </div>
      </div>
    </div>
    <div class="update-time">
      <span></span>
      <button @click="forceUpdate( $event, 'all' )">全部拉取</button>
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
  grid-template-columns: 1fr;
  gap: 3vw 4vw;
  @media screen and ( orientation: portrait ) {
    box-shadow: 0 0 3vh 1vh var( --main-color-aa );
    border-radius: 3vh;
    padding: 3vh;
    gap: 2vh
  }
  &:hover {
    box-shadow: 0 0 3vw 1vw var( --focus-color-aa );
    @media screen and ( orientation: portrait ) {
      box-shadow: 0 0 3vh 1vh var( --focus-color-aa );
    }
  }
  .setting {
    grid-column: 1 / auto;
    display: flex;
    justify-content: flex-end;
    align-items: center;
    @media screen and ( orientation: portrait ) {
      grid-column: 1 / 2;
    }
    button {
      grid-column: 3/4;
      border: none;
      background: none;
      display: inline;
      font-size: 1.1em;
      font-weight: bold;
      color: var( --main-color );
      cursor: pointer;
      &:hover {
        filter: o;
        color: var( --focus-color );
      }
    }
  }
  .grid-outside {
    display: grid;
    width: 100%;
    grid-template-columns: repeat( auto-fill, minmax( 350px, 1fr ) );
    gap: 3vw 4vw;
    @media screen and ( orientation: portrait ) {
      grid-template-columns: 1fr;
      gap: 2vh;
    }
    .inner {
      display: flex;
      flex-direction: column;
      justify-content: flex-start;
      align-items: center;
      border-radius: 3vw;
      border-style: none;
      box-shadow: 0 0 1.5vw 0.8vw var( --main-color-aa );
      padding: 2.5vw;
      @media screen and ( orientation: portrait ) {
        box-shadow: 0 0 1.5vh 0.8vh var( --main-color-aa );
        padding: 1vh 1.5vh;
      }
      .title {
        margin-top: 0;
        margin-bottom: 1.25vw;
        text-align: center;
        font-weight: bold;
        color: var( --main-color );
        font-size: 1.3em;
        @media screen and ( orientation: portrait ) {
          font-size: 1.2em;
          margin-bottom: 0.5vw;
        }
        &.click-able {
          cursor: pointer;
        }
      }
      .container {
        width: 100%;
        height: 16em;
        display: flex;
        flex-direction: column;
        justify-content: space-between;
        align-items: center;
        @media screen and ( orientation: portrait ) {
          min-height: 3em;
          height: auto;
          flex-direction: row;
          flex-wrap: wrap;
        }
        p {
          text-align: center;
          display: inline-flex;
          justify-content: center;
          align-items: center;
          @media screen and ( orientation: portrait ) {
            flex: 0 0 33%;
          }
        }
        .landscape {
          display: auto;
          @media screen and ( orientation: portrait ) {
            display: none;
          }
        }
        .portrait {
          display: none;
          @media screen and ( orientation: portrait ) {
            display: inherit;
          }
        }
      }
      .downcontainer {
        width: 100%;
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-top: 1.25vw;
        @media screen and ( orientation: portrait ) {
          margin-top: 0;
        }
        .total-part {
          width: 100%;
          height: 0.3em;
          background-color: var( --main-color-33 );
          border-radius: 0.15em;
          overflow: hidden;
          .used-part {
            width: 0%;
            height: 100%;
            background-color: var( --main-color );
          }
        }
        .total-part.none {
          background: transparent;
        }
        button {
          border: none;
          background: none;
          display: inline;
          font-size: 0.8rem;
          font-weight: bold;
          width: 4em;
          color: var( --main-color );
          cursor: pointer;
          &:hover {
            filter: o;
            color: var( --focus-color );
          }
        }
      }
      &:hover {
        box-shadow: 0 0 1.5vw 0.8vw var( --focus-color-aa );
        @media screen and ( orientation: portrait ) {
          box-shadow: 0 0 1.5vh 0.8vh var( --focus-color-aa );
        }
        .title {
          color: var( --focus-color );
        }
        .downcontainer .total-part {
          background-color: var( --focus-color-33 );
          .used-part {
            background-color: var( --focus-color );
          }
        }
        .downcontainer .total-part.none {
          background-color: transparent;
        }
      }
    }
  }
  .update-time {
    display: flex;
    grid-column: 1 / auto;
    justify-content: space-between;
    align-items: center;
    width: 100%;
    @media screen and ( orientation: portrait ) {
      margin-top: 0;
      grid-column: 1 / 2;
    }
    button {
      border: none;
      background: none;
      display: inline;
      font-size: 1.1em;
      font-weight: bold;
      color: var( --main-color );
      cursor: pointer;
      &:hover {
        filter: o;
        color: var( --focus-color );
      }
    }
  }
}
</style>