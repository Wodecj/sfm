<script setup>
</script>

<template>
<RouterView v-slot="{ Component }">
  <Suspense>
    <Component :is="Component"/>
  </Suspense>
</RouterView>
</template>

<style scoped lang="less">
</style>
