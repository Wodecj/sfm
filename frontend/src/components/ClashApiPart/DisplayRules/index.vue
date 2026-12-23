<script setup>
import { useRoute } from 'vue-router'
import { reactive } from 'vue'

import { getRules } from '../CommonFunction.js'

import RuleItem from './RuleItem.vue'

const { meta: { type } } = useRoute()

console.log( type )

const ruleArr = await getRules().then( rules => reactive( rules.filter( ({ type: rType }) => rType.toLowerCase() === type ) ) )


</script>

<template>
<div class="inner">
  <div class="rules">
    <RuleItem v-for="rule in ruleArr" :rule="rule" :key="rule.id"/>
  </div>
</div>
<div class="footbar">
  <button @click="$router.push( { name: 'index' } )">&nbsp;返回&nbsp;</button>
</div>
</template>

<style scoped lang="less">
.inner {
  width: 100%;
  overflow-y: overlay;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: center;
  margin-top: -20px;
  &::-webkit-scrollbar {
    width: 3px;
    background-color: transparent;
  }
  &::-webkit-scrollbar-button {
    display: none;
  }
  &::-webkit-scrollbar-track {
    background-color: transparent;
  }
  &::-webkit-scrollbar-thumb {
    background: transparent;
    border-radius: 3px;
  }
  &:hover{
    &::-webkit-scrollbar-thumb {
      background: #aaa5;
      border-radius: 3px;
    }
  }
  // .header-part {
  //   width: calc( 100vw - 14vw );
  //   position: sticky;
  //   top: 0;
  //   backdrop-filter: blur( 10px );
  //   padding: 20px 10px;
  //   z-index: 2;
  //   @media screen and ( orientation: portrait ) {
  //     width: calc( 100vw - 12vh );
  //   }
  //   .status {
  //     display: flex;
  //     justify-content: flex-start;
  //     align-items: center;
  //     margin-bottom: 10px;
  //     div {
  //       cursor: pointer;
  //       color: var( --main-color );
  //       font-weight: bold;
  //       padding: 5px 0.7em;
  //       border: 3px solid;
  //       border-color: transparent;
  //       border-radius: 1.5em;
  //       &.on {
  //         border-color: var( --main-color );
  //       }
  //       &:hover {
  //         color: var( --focus-color );
  //         border-color: var( --focus-color );
  //       }
  //     }
  //   }
  //   .filter {
  //     width: 100%;
  //     input[type="text"] {
  //       width: 100%;
  //     }
  //   }
  // }
  .rules {
    width: 100%;
    height: 100%;
    display: grid;
    grid-template-columns: 1fr 1fr;
    grid-auto-rows: min-content;
    gap: 1vw;
    padding: 0 10px;
    @media screen and ( orientation: portrait ) {
      gap: 1vh;
    }
    @media screen and ( orientation: portrait ) and ( max-width: 600px ) {
      grid-template-columns: 1fr;
    }
  }
}
.footbar {
  justify-content: flex-end;
  .pause-start-clear {
    display: flex;
    justify-content: flex-start;
    align-items: center;
    &>div {
      cursor: pointer;
      fill: var( --main-color );
      &:hover {
        fill: var( --focus-color );
      }
    }
  }
}
</style>