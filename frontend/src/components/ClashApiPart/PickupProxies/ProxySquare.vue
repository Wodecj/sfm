<script setup>
import { computed } from 'vue'
import { proxiesObject } from '../CommonFunction.js'

const props = defineProps({
  name: String,
  selected: Boolean
})

const delayColor = computed(() => {
  const result = { node: true }
  const { delay } = proxiesObject[ props.name ]
  if ( delay === 0 ) result.t = true
  else if ( delay > 0 && delay <= 100 ) result.g = true
  else if ( delay > 100 && delay <= 200 ) result.y = true
  else if ( delay > 200 && delay <= 500 ) result.o = true
  else if ( delay > 500 ) result.red = true
  return result
})
</script>

<template>
<div :class="{ square: true, selected }"><div :class="delayColor"></div></div>
</template>

<style scoped lang="less">
.square {
  margin: 1px;
  width: 1em;
  height: 1em;
  border-radius: 1em;
  &.selected {
    border-width: 2px;
    border: 2px solid var( --main-color );
  }
  .node {
    width: 100%;
    height: 100%;
    border-radius: 0.8em;
    background-color: var( --n-r );
    transform: scale( 0.7 );
    border-width: 0;
    border-style: solid;
    border-color: var( --main-color );
    &.red {
      background-color: var( --n-red );
    }
    &.o {
      background-color: var( --n-o );
    }
    &.y {
      background-color: var( --n-y );
    }
    &.g {
      background-color: var( --n-g );
    }
    &.t {
      border-width: 3px;
      background-color: transparent;
    }
  }
}
</style>