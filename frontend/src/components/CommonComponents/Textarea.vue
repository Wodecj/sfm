<script setup>
import { computed } from 'vue'
const props = defineProps([ 'name', 'label', 'placeholder', 'opt', 'modelValue', 'button', 'action' ])
const emits = defineEmits(['update:modelValue'])
const data = computed({
  get: () => props.modelValue,
  set: val => { emits( 'update:modelValue', val ) }
})
const mirrorText = computed(() => {
  const s = String( props.modelValue ?? '' )
  return s.endsWith( '\n' ) ? s + ' ' : s
})
</script>

<template>
<div class="item">
  <label :for="name">备注：</label>
  <div class="textarea-outside">
    <div class="text" aria-hidden="true">{{ mirrorText }}</div>
    <textarea :name="name" :id="name" v-model="data"></textarea>
  </div>
  <button v-if="button" @click="action">{{ button }}</button>
</div>
</template>

<style scoped lang="less">
.item {
  grid-column: 1 / 3;
  height: auto;
  align-items: flex-start;
  @media screen and ( orientation: portrait ) {
    grid-column: 1/2;
  }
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
  .textarea-outside {
    width: 0;
    flex: 1 1 auto;
    position: relative;
    .text {
      width: 100%;
      min-height: 1.5em;
      color: transparent;
      padding: 0.1em;
      white-space: pre-wrap;
      word-break: break-word;
    }
    textarea {
      position: absolute;
      left: 0;
      top: 0;
      width: 100%;
      height: 100%;
    }
  }
}
</style>