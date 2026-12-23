<script setup>
</script>

<template>
<div class="outside">
  <RouterView v-slot="{ Component }">
    <Suspense>
      <Component :is="Component"/>
    </Suspense>
  </RouterView>
</div>
</template>

<style lang="less">
.outside {
  width: 100%;
  border-radius: 3vw;
  border-style: none;
  box-shadow: 0 0 3vw 1vw var( --main-color-aa );
  padding: 3vw;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  align-items: center;
  @media screen and ( orientation: portrait ) {
    box-shadow: 0 0 3vh 1vh var( --main-color-aa );
    border-radius: 3vh;
    padding: 3vh;
  }
  &:hover {
    box-shadow: 0 0 3vw 1vw var( --focus-color-aa );
    @media screen and ( orientation: portrait ) {
      box-shadow: 0 0 3vh 1vh var( --focus-color-aa );
    }
  }
}

.otitle {
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  font-weight: bold;
  color: var( --main-color );
  font-size: 2em;
  margin-bottom: 3vw;
  @media screen and ( orientation: portrait ) {
    margin-bottom: 3vh;
  }
}
.inner {
  width: 100%;
  height: 100%;
  flex: 1 1 0;
  display: grid;
  padding: 0 1vw;
  @media screen and ( orientation: portrait ) {
    padding: 0 1vh;
  }
}
.footbar {
  width: 100%;
  display: flex;
  justify-content: flex-end;
  align-items: center;
  margin-top: 3vw;
  @media screen and ( orientation: portrait ) {
    margin-top: 3vh;
  }
  button {
    font-weight: bold;
    color: var( --main-color );
    border: none;
    font-size: 1.1em;
    cursor: pointer;
    padding: 0;
    &:hover {
      color: var( --focus-color );
    }
  }
}
.item {
  width: 100%;
  display: flex;
  justify-content: flex-start;
  align-items: center;
  color: var( --main-color );
  font-weight: bold;
  &:hover {
    label {
      color: var( --focus-color );
    }
    input[type="text"],
    select {
      border-color: var( --focus-color );
    }
  }
  &:has(input[type="text"]:focus, select:focus) {
    label {
      color: var( --focus-color );
    }
  }
  &:has(input[type="radio"]) {
    label {
      cursor: pointer;
    }
  }
}
</style>