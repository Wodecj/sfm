<script setup>
defineProps(['title'])
</script>

<template>
  <div class="grid-outside">
    <div v-if="title" class="title">{{ title }}</div>
    <slot />
  </div>
</template>

<style scoped lang="less">
.grid-outside {
  .title {
    width: 100%;
    display: flex;
    justify-content: center;
    align-items: center;
    grid-column: 1 / 3;
    color: var(--main-color);
    font-weight: 700;
    @media screen and (orientation: portrait) {
      grid-column: 1 / 2;
    }
  }
  &:hover .title {
    color: var(--focus-color);
  }
}
</style>
