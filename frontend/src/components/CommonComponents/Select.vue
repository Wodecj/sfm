<script setup>
import { computed } from 'vue'
const props = defineProps([ 'name', 'label', 'opts', 'action', 'modelValue' ])
const data = computed({
  get: () => props.modelValue,
  set: val => {
    emits( 'update:modelValue', val )
    if ( props.action !== void 0 ) props.action()
  }
})
const emits = defineEmits(['update:modelValue'])
</script>

<template>
<div class="item">
  <label :for="name">{{label}}：</label>
  <select v-model="data" :title="name">
    <template v-for="item in opts" :key="item.value">
      <option v-if="item.disabled" disabled :value="item.value">{{ item.title }}</option>
      <option v-else :value="item.value">{{ item.title }}</option>
    </template>
  </select>
</div>
</template>

<style scoped lang="less">
</style>