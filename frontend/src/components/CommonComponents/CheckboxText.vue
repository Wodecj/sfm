<script setup>
import { computed } from 'vue'
const props = defineProps([ 'name', 'label', 'placeholder', 'opt', 'modelValue', 'status' ])
const data = computed({
  get: () => props.modelValue,
  set: val => { emits( 'update:modelValue', val ) }
})
const vStatus = computed({
  get: () => props.status,
  set: val => { emits( 'update:status', val ) }
})
const emits = defineEmits([ 'update:modelValue', 'update:status' ])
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
  <input type="checkbox" :name="name" :id="name" v-model="vStatus">
  <input v-if="type === 'normal'" v-show="status" type="text" :name="name" v-model.trim="data" :placeholder="placeholder">
  <input v-if="type === 'lazy'" v-show="status" type="text" :name="name" v-model.trim.lazy="data" :placeholder="placeholder">
  <input v-if="type === 'number'"  v-show="status" type="text" :name="name" v-model.trim.number="data" :placeholder="placeholder">
  <input v-if="type === 'lazy-number'" v-show="status" type="text" :name="name" v-model.trim.number.lazy="data" :placeholder="placeholder">
</div>
</template>

<style scoped lang="less">
</style>