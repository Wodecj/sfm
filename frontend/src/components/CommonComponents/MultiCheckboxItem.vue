<script setup>
import { computed, onMounted, ref } from 'vue'
const props = defineProps( [ 'name', 'title', 'value', 'modelValue' ] )
const input = ref()
const id = ref( `${props.name}-${props.value}` )
const emits = defineEmits([ 'update:modelValue' ])
const data = computed({
  get: () => props.modelValue,
  set: val => emits( 'update:modelValue', val )
})
let clickIt = () => {}
onMounted( () => { clickIt = () => input.value.click() } )
</script>

<template>
<div class="item" @click="clickIt">
  <label :for="id">{{ title }}</label>
  <input type="checkbox" ref="input" :name="id" :id="id" :value="value" v-model="data">
</div>
</template>

<style scoped lang="less">
.item {
  height: auto;
  padding: 0.6em;
  justify-content: center !important;
  cursor: pointer;
  border: 3px solid var( --main-color-33 );
  border-radius: 0.6em;
  &:hover {
    border-color: var( --focus-color-33 );
    label {
      color: var( --focus-color );
    }
  }
  @media screen and ( orientation: portrait ) {
    padding: 1vh;
  }
  &.selected {
    border-color: var( --main-color );
    &:hover {
      border-color: var( --focus-color );
    }
  }
  input[type="checkbox"] {
    display: none;
  }
  & * {
    cursor: pointer;
  }
  label {
    text-align: center;
    flex: 1 1 auto;
    width: auto;
  }
}
</style>