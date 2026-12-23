<script setup>
import { ref, computed } from 'vue'

import MultiCheckboxItem from './MultiCheckboxItem.vue'
import GridOutside from './GridOutside.vue'
import TextButton from './TextButton.vue'

const props = defineProps( [ 'name', 'title', 'items', 'status', 'modelValue', 'action', 'canAdd', 'addTitle', 'placeholder' ] )
const emits = defineEmits([ 'update:modelValue', 'update:items' ])
const data = computed({
  get: () => props.modelValue,
  set: val => {
    emits( 'update:modelValue', val )
    if ( props.action !== void 0 ) props.action()
  }
})
const array = computed({
  get: () => props.items,
  set: val => emits( 'update:items', val )
})
const hasItem = ( item, arr ) => {
  let result = false
  for ( const i of arr ) if ( i === item ) result = true
  return result
}
const selectedItem = computed(() => {
  const result = []
  for ( const item in props.modelValue ) {
    const value = props.modelValue[ item ]
    for ( const i of array.value ) {
      if ( i.value === value ) {
        result.push( i )
        break
      }
    }
  }
  return result
})
const otherItem = computed( () => array.value.filter( i => ! hasItem( i.value, props.modelValue ) ) )
const newItem = ref('' )
const addNewItem = () => {
  if ( newItem.value === '' ) return
  if ( array.value.indexOf( newItem.value ) === -1 ) array.value.push( { title: newItem.value, value: newItem.value } )
  if ( data.value.indexOf( newItem.value ) === -1 ) data.value.push( newItem.value )
}
</script>

<template>
<div class="cover">
  <div class="title" v-if="title">
    <p>{{ title }}</p>
    <slot></slot>
  </div>
  <template v-if="status !== false && array.length > 0">
    <div class="gap"></div>
    <GridOutside>
      <MultiCheckboxItem v-for="item in selectedItem" class="selected" :name="name" :title="item.title" :value="item.value" v-model="data" :key="item.value" />
      <MultiCheckboxItem v-for="item in otherItem" :name="name" :title="item.title" :value="item.value" v-model="data" :key="item.value" />
    </GridOutside>
  </template>
  <template v-if="canAdd === true">
    <div class="gap"></div>
    <TextButton :name="`add-${name}`" v-model.trim="newItem" :label="addTitle" :placeholder="placeholder" button="添加" :action="addNewItem"/>
  </template>
</div>
</template>

<style scoped lang="less">
.cover {
  width: 100%;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: center;
  .title {
    width: 100%;
    display: flex;
    justify-content: center;
    align-items: center;
    p {
      font-weight: bold;
      color: var( --main-color );
    }
  }
  .grid-outside {
    width: 100%;
    display: grid;
    grid-template-columns: repeat( auto-fill, minmax( 10em, 1fr ) );
    grid-auto-rows: auto;
    gap: 0.6em;
  }
  &:hover {
    .title p {
      color: var( --focus-color );
    }
  }
}
</style>