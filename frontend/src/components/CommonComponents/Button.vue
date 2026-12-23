<script setup>
defineProps(['name', 'label', 'action'])
</script>

<template>
  <div class="item">
    <button :name="name" :id="name" @click="(...args) => action && action(...args)">{{ label }}</button>
  </div>
</template>

<style scoped lang="less">
button {
  border: 0;
  padding: 0;
  margin: 0;
  font-size: 1em;
  font-weight: 700;
  color: var(--main-color);
  cursor: pointer;
  &:hover {
    color: var(--focus-color);
  }
}
</style>
