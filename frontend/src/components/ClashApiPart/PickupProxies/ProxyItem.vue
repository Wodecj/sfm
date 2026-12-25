<script setup>
import { computed, ref, toRefs } from 'vue'

import { proxiesObject, parsedType, changeSeleted, providersObject, refreshDelay } from '../CommonFunction.js'

const clickable = ref( true )
const props = defineProps({
  group: String,
  type: String,
  name: String,
  selected: Boolean,
  showProvider: Boolean
})

if ( props.type.toLowerCase() !== 'selector' ) clickable.value = false

const selectThis = () => clickable.value && ! props.selected ? changeSeleted( props.group, props.name ) : void 0

const { type, delay } = toRefs( proxiesObject[ props.name ] )

const provider = computed(() => {
  for ( const tag of Object.keys( providersObject ) ) {
    const { outbounds } = providersObject[ tag ]
    if ( outbounds.indexOf( props.name ) > -1 ) return tag
  }
  return void 0
})

const delayText = computed( () => {
  let result = delay.value
  if ( delay.value === -1 ) result = '-'
  if ( delay.value === 0 ) result = '...'
  return result
})

const delayColor = computed(() => {
  const result = { 'proxy-delay': true }
  const d = delay.value
  if ( d === 0 ) result.t = true
  else if ( d > 0 && d <= 100 ) result.g = true
  else if ( d > 100 && d <= 200 ) result.y = true
  else if ( d > 200 && d <= 500 ) result.o = true
  else if ( d > 500 ) result.red = true
  return result
})

</script>

<template>
<div :class="{ proxy: true, selected, clickable }" @click="selectThis">
  <div class="proxy-name">{{ name }}</div>
  <div class="proxy-gap"></div>
  <div class="type-and-delay">
    <span class="proxy-type">{{ parsedType( type ) }}</span>
    <span class="provider-name" v-if="showProvider && provider !== void 0">{{ provider }}</span>
    <span :class="delayColor">{{ delayText }}</span>
  </div>
</div>
</template>

<style scoped lang="less">
.proxy {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  align-items: flex-start;
  border: 3px solid var( --main-color-33 );
  border-radius: 0.9em;
  padding: 0.6em;
  &.selected {
    border-color: var( --main-color );
  }
  &.clickable {
    cursor: pointer;
  }
  &:hover {
    border-color: var( --focus-color-33 );
    box-shadow: 0 0 0.5vw 0.3vw var( --focus-color-33 );
    &.selected {
      border-color: var( --focus-color );
      box-shadow: 0 0 0.5vw 0.3vw var( --focus-color-aa );
    }
    .proxy-name {
      color: var( --focus-color );
    }
    .provider-name {
      color: var( --focus-color );
    }
  }
  @media screen and ( orientation: portrait ) {
    padding: 1vh;
    &:hover {
      box-shadow: 0 0 0.5vh 0.3vh var( --focus-color-33 );
      &.selected {
        box-shadow: 0 0 0.5vh 0.3vh var( --focus-color-aa );
      }
    }
  }
  .proxy-gap {
    width: 100%;
    height: 0.2em;
  }
  .proxy-name {
    width: 100%;
    font-size: 0.9em;
    font-weight: bold;
    color: var( --main-color );
    @media screen and ( orientation: portrait ) {
      font-size: 15px;
      font-weight: normal;
    }
    @media screen and ( orientation: portrait ) and ( max-width: 600px ) {
      font-size: 14px;
      font-weight: normal;
    }
    @media screen and ( orientation: portrait ) and ( max-width: 420px ) {
      font-size: 13px;
      font-weight: normal;
    }
  }
  .type-and-delay {
    width: 100%;
    display: flex;
    justify-content: space-between;
    span {
      font-size: 12px;
      &.provider-name {
        scale: 0.8;
        color: var( --main-color );
      }
      &.proxy-delay {
        color: var( --n-r );
        &.red {
          color: var( --n-red );
        }
        &.o {
          color: var( --n-o );
        }
        &.y {
          color: var( --n-y );
        }
        &.g {
          color: var( --n-g );
        }
        &.t {
          color: var( --main-color );
        }
      }
    }
  }
}
</style>