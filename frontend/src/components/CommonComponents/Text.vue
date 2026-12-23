<script setup>
import { computed } from 'vue';
const props = defineProps([ 'name', 'label', 'placeholder', 'opt', 'action', 'modelValue' ])
const data = computed({
  get: () => props.modelValue,
  set: val => {
    emits( 'update:modelValue', val )
    props.action( val )
  }
})

const emits = defineEmits(['update:modelValue'])
const type = computed( () => {
  if ( props.opt !== void 0 ) {
    if ( props.opt.lazy === true && props.opt.number !== true ) return 'lazy'
    if ( props.opt.lazy !== true && props.opt.number === true ) return 'number'
    if ( props.opt.lazy === true && props.opt.number === true ) return 'lazy-number'
  }
  return 'normal'
})
</script>

<template>
<div class="item">
  <label :for="name">{{label}}：</label>
  <input v-if="type === 'normal'" type="text" :name="name" :id="name" v-model.trim="data" :placeholder="placeholder">
  <input v-if="type === 'lazy'" type="text" :name="name" :id="name" v-model.trim.lazy="data" :placeholder="placeholder">
  <input v-if="type === 'number'" type="text" :name="name" :id="name" v-model.trim.number="data" :placeholder="placeholder">
  <input v-if="type === 'lazy-number'" type="text" :name="name" :id="name" v-model.trim.number.lazy="data" :placeholder="placeholder">
</div>
</template>

<style scoped lang="less">
</style>