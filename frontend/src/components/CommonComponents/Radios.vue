<script setup>
import { computed } from 'vue';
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
  <p>{{ label }}：</p>
  <template v-for="( item, index ) in opts" :key="item.value">
    <input v-if="item.disabled" type="radio" disabled :name="name + '-' + index" :id="name + '-' + index" :value="item.value" v-model="data">
    <input v-else type="radio" :name="name + '-' + index" :id="name + '-' + index" :value="item.value" v-model="data">
    <label :for="name + '-' + index">{{ item.title }}</label>
  </template>
</div>
</template>

<style scoped lang="less">
</style>