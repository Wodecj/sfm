<script setup>
defineProps(['title'])
</script>

<template>
  <div class="otitle">{{ title }}</div>
  <div class="inner">
    <slot />
  </div>
  <div class="footbar">
    <slot name="footer" />
  </div>
</template>

<style scoped lang="less">
.inner {
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: flex-start;
}
</style>
