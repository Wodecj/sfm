<script setup>
import { ref, computed } from 'vue'
const props = defineProps( [ 'name', 'label', 'value', 'modelValue' ] )
const id = ref( `${props.name}-${props.value}` )
const emits = defineEmits([ 'update:modelValue' ])
const data = computed({
  get: () => props.modelValue,
  set: val => emits( 'update:modelValue', val )
})
</script>

<template>
<input type="radio" :name="id" :id="id" :value="value" v-model="data">
<label :for="id">{{ label }}</label>
</template>

<style scoped lang="less">
</style>