<script setup>
import { ref, toRefs, onMounted } from 'vue'

import { changeRuleStatus } from '../CommonFunction.js'

const props = defineProps( { rule: Object } )
const { uuid, enabled, payload, proxy } = toRefs( props.rule )
const container = ref( null )

onMounted( () => container.value.addEventListener( 'click', () => changeRuleStatus( uuid.value ).then( () => {
  alert( '规则状态修改成功 喵' )
  enabled.value = ! enabled.value 
} ), () => alert( '规则状态修改失败 喵' ) ) )

</script>

<template>
<div :class="{ rule: true, enabled: enabled }" ref="container">
  <div class="payload">{{ payload }}</div>
  <div class="proxy">{{ proxy }}</div>
</div>
</template>

<style scoped lang="less">
.rule {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  align-items: flex-start;
  border: 3px solid var( --main-color-33 );
  border-radius: 0.9em;
  padding: 0.6em;
  cursor: pointer;
  &.enabled {
    border-color: var( --main-color );
  }
  &:hover {
    border-color: var( --focus-color-33 );
    &.enabled {
      border-color: var( --focus-color );
    }
    .proxy {
      color: var( --focus-color );
    }
  }
  @media screen and ( orientation: portrait ) {
    padding: 1vh;
  }
  .proxy {
    width: 100%;
    font-size: 0.9em;
    font-weight: bold;
    color: var( --main-color );
    @media screen and ( orientation: portrait ) {
      font-size: 15px;
      font-weight: normal;
    }
    @media screen and ( orientation: portrait ) and ( max-width: 600px ) {
      font-size: 14px;
      font-weight: normal;
    }
    @media screen and ( orientation: portrait ) and ( max-width: 420px ) {
      font-size: 13px;
      font-weight: normal;
    }
  }
  .payload {
    display: flex;
    justify-content: flex-start;
    align-items: center;
    font-weight: bold;
    margin-bottom: 0.5em;
  }
}
</style>