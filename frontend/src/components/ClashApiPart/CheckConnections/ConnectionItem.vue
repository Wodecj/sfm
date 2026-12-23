<script setup>
import { ref, reactive, toRefs, watchEffect } from 'vue'
import { unitConversion } from '../../UnitConversion'
import relativeTime from 'dayjs/plugin/relativeTime'
import 'dayjs/locale/zh-cn'
import dayjs from 'dayjs'
dayjs.extend( relativeTime )
dayjs.locale( 'zh-cn' )
const props = defineProps( { connection: Object } )
const { alive, start, end, upload, download, process, net, sIP, sPort, host, dIP, dPort, rule, inbound, chains } = toRefs( props.connection )
const instance = reactive({ up: 0, down: 0 })
const lastData = { up: upload.value, down: download.value }
const showSpeed = ref( window.localStorage.getItem( 'showSpeed' ) === 'true' )
watchEffect(() => {
  instance.up = upload.value - lastData.up
  instance.down = download.value - lastData.down
  lastData.up = upload.value
  lastData.down = download.value
})
</script>

<template>
<div class="connection">
  <div class="process-type-network">
    <span class="process">{{ process }}</span>
    <span class="type-network">{{ inbound }}<sup>{{ net === 'tcp' ? 'T' : 'U' }}</sup></span>
  </div>
  <div class="medium">
    <div class="in-out">
      <span class="in">{{ sIP }}:{{ sPort }}</span>
      <span class="out">{{ host !== '' ? host : dIP }}:{{ dPort }}</span>
    </div>
    <div class="rule">{{ rule }}</div>
    <div class="speed" v-show="showSpeed">
      <span v-if="alive" class="up">↑ {{unitConversion( instance.up )}}/s</span>
      <span v-else class="up">↑ {{unitConversion( upload )}}</span>
      <span class="transparent">啊</span>
      <span v-if="alive" class="down">↓ {{unitConversion( instance.down )}}/s</span>
      <span v-else class="down">↓ {{unitConversion( download )}}</span>
    </div>
  </div>
  <div class="outbound-process-duration">
    <span class="outbound">{{ chains[ 0 ] }}</span>
    <span class="duration">{{ dayjs( end ).from( dayjs( start ), true ) }}</span>
  </div>
</div>
</template>

<style scoped lang="less">
.connection {
  border-top: 1px dashed var( --main-color-33 );
  border-bottom: 3px solid var( --main-color );
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: flex-start;
  position: relative;
  * {
    font-size: 16px;
  }
  @media screen and ( orientation: portrait ) {
    * {
      font-size: 14px;
    }
  }
  @media screen and ( orientation: portrait ) and ( max-width: 600px ) {
    * {
      font-size: 12px;
    }
  }
  padding: calc( 1.5em + 1px ) 0 calc( 1em + 5px ) 0;
  .process-type-network {
    position: absolute;
    width: 100%;
    display: flex;
    top: 0;
    left: 0;
    font-weight: bold;
    justify-content: space-between;
    align-items: center;
    z-index: 0;
    color: var( --main-color );
    .process {
      font-weight: bold;
    }
    .type-network {
      width: fit-content;
      flex: 0 0 fit-content;
      sup {
        font-size: 12px;
      }
    }
  }
  .medium {
    width: 100%;
    height: 100%;
    display: grid;
    gap: 3px;
    .in-out {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 10px;
      .out {
        display: flex;
        justify-content: flex-end;
      }
    }
    .rule {
      display: flex;
      justify-content: center;
      align-items: center;
      font-weight: bold;
    }
    .speed {
      display: grid;
      width: 100%;
      grid-template-columns: 1fr 1em 1fr;
      .up {
        text-align: right;
      }
      .transparent {
        color: transparent;
      }
      .down {
        text-align: left;
      }
    }
  }
  .outbound-process-duration {
    position: absolute;
    bottom: 0;
    left: 0;
    width: 100%;
    display: flex;
    font-weight: bold;
    justify-content: space-between;
    align-items: flex-end;
    color: var( --main-color );
    .duration {
      flex: 0 0 fit-content;
      width: fit-content;
    }
  }
  &:hover {
    border-top-color: var( --focus-color-33 );
    border-bottom-color: var( --focus-color );
    .process-type-network,
    .outbound-process-duration {
      color: var( --focus-color );
    }
  }
}
</style>