<script setup>
import { computed } from 'vue';
const props = defineProps([ 'name', 'label', 'placeholder', 'button', 'action', 'opt', 'modelValue' ])
const data = computed({
  get: () => props.modelValue,
  set: val => { emits( 'update:modelValue', val ) }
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
  <button v-if="button" @click="action">{{ button }}</button>
</div>
</template>

<style scoped lang="less">
button {
  flex: 0 0 3em;
  border: 0;
  font-weight: bold;
  font-size: 0.9rem;
  color: var( --main-color );
  cursor: pointer;
  &:hover {
    color: var( --focus-color );
  }
}
</style>