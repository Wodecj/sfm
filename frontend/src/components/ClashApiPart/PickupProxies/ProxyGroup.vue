<script setup>
import { computed, toRef } from 'vue'

import { parsedType, proxiesObject, testGroup, nodeTestSettings, startSetting } from '../CommonFunction.js'

import ProxySquare from './ProxySquare.vue'
import ProxyItem from './ProxyItem.vue'

const props = defineProps({
  group: String,
  last: Boolean,
})
const { group } = props
if ( nodeTestSettings.groups[ group ] === void 0 ) {
  nodeTestSettings.groups[ group ] = {
    testUrl: '',
    orderBy: '',
    hideNoDelay: '',
    closed: true
  }
}

if (
  nodeTestSettings.groups[ group ].closed === void 0 ||
  typeof nodeTestSettings.groups[ group ].closed !== 'boolean'
) nodeTestSettings.groups[ group ].closed = true
const closed = toRef( nodeTestSettings.groups[ group ], 'closed' )
const changeClosed = () => { closed.value = ! closed.value }
const setthis = () => startSetting( group )
const testing = toRef( proxiesObject[ group ], 'testing' )

const sortedArr = computed(() => {  
  const config = {
    orderBy: nodeTestSettings.groups[ group ].orderBy,
    hideNoDelay: nodeTestSettings.groups[ group ].hideNoDelay,
  }  
  if ( config.orderBy === '' ) config.orderBy = nodeTestSettings.orderBy
  if ( config.hideNoDelay === '' ) config.hideNoDelay = nodeTestSettings.hideNoDelay
  const orderGroup = proxiesObject[ group ].outbounds.filter( p => proxiesObject[ p ].type !== 'dns' )
  let handledGroup = void 0
  const result = []
  switch ( config.orderBy ) {
    case 'delay-up': {
      handledGroup = orderGroup.map( name => {
        const { delay } = proxiesObject[ name ]
        return { name, delay }
      }).sort( ( a, b ) => {
        if ( a.delay <= 0 && b.delay > -1 ) return 1
        if ( b.delay <= 0 && a.delay > -1 ) return -1
        if ( a.delay <= -1 && b.delay <= -1 ) return 0
        return a.delay - b.delay
      }).map( p => p.name )
      break
    }
    case 'delay-down': {
      handledGroup = orderGroup.map( name => {
        const { delay } = proxiesObject[ name ]
        return { name, delay }
      }).sort( ( a, b ) => {
        if ( a.delay === -1 && b.delay > -1 ) return -1
        if ( b.delay === -1 && a.delay > -1 ) return 1
        if ( a.delay === -1 && b.delay === -1 ) return 0
        return b.delay - a.delay
      }).map( p => p.name )
      break
    }
    case 'config': {
      handledGroup = orderGroup
      break
    }
  }
  for ( const p of handledGroup ) {
    const tempObj = { name: p, show: true }
    if (
      config.hideNoDelay &&
      ! new Set([
        'selector',
        'urltest',
        'direct',
        'block',
      ]).has( proxiesObject[ p ].type.toLowerCase() ) &&
      proxiesObject[ p ].delay === -1
    ) tempObj.show = false
    result.push( tempObj )
  }
  return result
})

const testThese = () => {
  if ( testing.value ) return
  testing.value = true
  testGroup( props.group ).then( () => { testing.value = false } )
}

</script>

<template>
<div class="group">
  <div :class="{ 'title-bar': true, opened: ! closed }">
    <div class="tags">
      <div class="text">
        <span class="group-name">{{ group }}</span>
        &nbsp;
        <div class="type-and-count">
          <span class="item-count">{{ sortedArr.length > sortedArr.filter( p => p.show ).length ? `${sortedArr.filter( p => p.show ).length}/${sortedArr.length}` : sortedArr.length }}</span>
          <span class="group-type">{{ parsedType( proxiesObject[ group ].type ) }}</span>
        </div>
      </div>
      &nbsp;
      <template v-if="sortedArr.length > 0">
        <div :class="{ closed: true, opened: ! closed }" @click="changeClosed">
          <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <polyline points="6 9 12 15 18 9"></polyline>
          </svg>
        </div>
        &nbsp;
      </template>
      <div :class="{ 'speed-test': true, testing }" @click="testThese">
        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"></polygon>
        </svg>
      </div>
    </div>
    <div class="settings" @click="setthis">
      <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 1024 1024" fill="currentColor">
        <path d="M1016.832 606.208q2.048 12.288-1.024 29.696t-10.24 35.328-17.408 32.256-22.528 20.48-21.504 6.144-20.48-4.096q-10.24-3.072-25.6-5.632t-31.232-1.024-31.744 6.656-27.136 17.408q-24.576 25.6-28.672 58.368t9.216 62.464q10.24 20.48-3.072 40.96-6.144 8.192-19.456 16.896t-29.184 15.872-33.28 11.264-30.72 4.096q-9.216 0-17.408-7.168t-11.264-15.36l-1.024 0q-11.264-31.744-38.4-54.784t-62.976-23.04q-34.816 0-62.976 23.04t-39.424 53.76q-5.12 12.288-15.36 17.92t-22.528 5.632q-14.336 0-32.256-5.12t-35.84-12.8-32.256-17.92-21.504-20.48q-5.12-7.168-5.632-16.896t7.68-27.136q11.264-23.552 8.704-53.76t-26.112-55.808q-14.336-15.36-34.816-19.968t-38.912-3.584q-21.504 1.024-44.032 8.192-14.336 4.096-28.672-2.048-11.264-4.096-20.992-18.944t-17.408-32.768-11.776-36.864-2.048-31.232q3.072-22.528 20.48-28.672 30.72-12.288 55.296-40.448t24.576-62.976q0-35.84-24.576-62.464t-55.296-38.912q-9.216-3.072-15.36-14.848t-6.144-24.064q0-13.312 4.096-29.696t10.752-31.744 15.36-28.16 18.944-18.944q8.192-5.12 15.872-4.096t16.896 4.096q30.72 12.288 64 7.68t58.88-29.184q12.288-12.288 17.92-30.208t7.168-35.328 0-31.744-2.56-20.48q-2.048-6.144-3.584-14.336t1.536-14.336q6.144-14.336 22.016-25.088t34.304-17.92 35.84-10.752 27.648-3.584q13.312 0 20.992 8.704t10.752 17.92q11.264 27.648 36.864 48.64t60.416 20.992q35.84 0 63.488-19.968t38.912-50.688q4.096-8.192 12.8-16.896t17.92-8.704q14.336 0 31.232 4.096t33.28 11.264 30.208 18.432 22.016 24.576q5.12 8.192 3.072 17.92t-4.096 13.824q-13.312 29.696-8.192 62.464t29.696 57.344 60.416 27.136 66.56-11.776q8.192-5.12 19.968-4.096t19.968 9.216q15.36 14.336 27.136 43.52t15.872 58.88q2.048 17.408-5.632 27.136t-15.872 12.8q-31.744 11.264-54.272 39.424t-22.528 64q0 34.816 18.944 60.928t49.664 37.376q7.168 4.096 12.288 8.192 11.264 9.216 15.36 23.552zM540.672 698.368q46.08 0 87.04-17.408t71.168-48.128 47.616-71.168 17.408-86.528-17.408-86.528-47.616-70.656-71.168-47.616-87.04-17.408-86.528 17.408-70.656 47.616-47.616 70.656-17.408 86.528 17.408 86.528 47.616 71.168 70.656 48.128 86.528 17.408z" p-id="3078"></path>
      </svg>
    </div>
  </div>
  <div class="proxies" v-show="! closed">
    <ProxyItem v-for="p in sortedArr" v-show="p.show" :group="group" :type="proxiesObject[ group ].type" :name="p.name" :selected="p.name === proxiesObject[ group ].now" :key="p.name" :show-provider="true" />
  </div>
  <div class="proxy-square" v-show="closed">
    <ProxySquare v-for="p in sortedArr" v-show="p.show" :name="p.name" :selected="p.name === proxiesObject[ group ].now" :key="p.name" />
  </div>
</div>
<div :class="{ gap: ! last, 'tiny-gap': last }"></div>
</template>

<style scoped lang="less">
@keyframes testing {
  from, to {
    scale: 1;
  }
  50% {
    scale: 1.2;
  }
}
.gap {
  flex: 0 0 2vw;
  @media screen and ( orientation: portrait ) {
    flex: 0 0 2vh;
  }
}
.group {
  width: 100%;
  .title-bar {
    width: 100%;
    padding: 1vw 0;
    display: flex;
    top: 0;
    justify-content: space-between;
    align-items: flex-end;
    z-index: 2;
    @media screen and ( orientation: portrait ) {
      padding: 1vh 0;
    }
    &.opened {
      position: sticky;
      backdrop-filter: blur( 5px );
    }
    .tags {
      display: flex;
      justify-content: flex-start;
      align-items: center;
      .text {
        display: flex;
        align-items: flex-end;
        .group-name {
          font-weight: bold;
          font-size: 1.3em;
          color: var( --main-color );
        }
        .type-and-count {
          width: auto;
          display: flex;
          flex-direction: column;
          justify-content: space-between;
          align-items: flex-start;
          .group-type {
            font-size: 12px;
            color: #888;
          }
          .item-count {
            font-size: 12px;
            color: var( --main-color );
          }
        }
      }
      .closed {
        padding: 0.2em 0.4em;
        cursor: pointer;
        font-weight: bold;
        border: 3px solid transparent;
        border-radius: 3em;
        display: inline-flex;
        justify-content: center;
        align-items: center;
        svg {
          stroke: var( --main-color );;
        }
        &.opened {
          svg {
            transform: rotate( 180deg );
          }
        }
        &:hover {
          border-color: var( --focus-color );
          svg {
            stroke: var( --focus-color );;
          }
        }
      }
      .speed-test {
        cursor: pointer;
        svg {
          stroke: var( --main-color );
        }
        &:hover {
          svg {
            stroke: var( --focus-color );
          }
        }
        &.testing {
          svg {
            stroke: var( --focus-color );
            animation: testing .7s 0s ease-in-out none normal infinite;
          }
        }
      }
    }
    .settings {
      cursor: pointer;
      svg {
        fill: var( --main-color );
      }
      &:hover {
        svg {
          fill: var( --focus-color );
        }
      }
    }
  }
  .proxies {
    margin-top: 0.8vw;
    display: grid;
    grid-template-columns: repeat( auto-fill, minmax( 10em, 1fr ) );
    gap: 0.5em;
    @media screen and ( orientation: portrait ) {
      margin-top: 0.8vh;
    }
    @media screen and ( orientation: portrait ) and ( max-width: 25em ) {
      grid-template-columns: 1fr 1fr;
    }
    @media screen and ( orientation: portrait ) and ( max-width: 15.5em ) {
      grid-template-columns: 1fr;
    }
  }
  .proxy-square {
    display: flex;
    flex-wrap: wrap;
  }
  &:hover {
    .title-bar {
      .tags {
        .group-name,
        .type-and-count .group-type,
        .type-and-count .item-count {
          color: var( --focus-color );
        }
      }
    }
  }
}
.tiny-gap {
  width: 100%;
  height: 0.8vw;
  flex: 0 0 0.8vw;
  @media screen and ( orientation: portrait ) {
    height: 0.8vh;
    flex: 0 0 0.8vh;
  }
}
</style>