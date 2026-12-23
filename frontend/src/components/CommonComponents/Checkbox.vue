<script setup>
import { computed } from 'vue'
const props = defineProps([ 'name', 'label', 'action', 'disabled', 'modelValue' ])
const emits = defineEmits([ 'update:modelValue' ])
const data = computed({
  get: () => props.modelValue,
  set: val => {
    emits( 'update:modelValue', val )
    if ( props.action !== void 0 ) props.action()
  }
})
</script>

<template>
<div class="item">
  <label :for="name">{{label}}：</label>
  <input v-if="disabled" type="checkbox" :name="name" :id="name" v-model="data" disabled>
  <input v-else="disabled" type="checkbox" :name="name" :id="name" v-model="data">
</div>
</template>

<style scoped lang="less">
</style>