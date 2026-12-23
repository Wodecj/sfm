import { reactive, ref } from 'vue'

let outboundTag = void 0
let providerArr = void 0
let outboundsArr = void 0
let tempOutbound = void 0
let statuses = void 0

const tempOutboundTemplate = {
  tag: '',
  type: '',
  enabled: true,
  defaultOut: '',
  fallbackd: false,
  interrupt: false,
  url: '',
  interval: '',
  tolerance: '',
  idle: '',
  outbounds: [],
  providers: [],
  includes: [],
  excludes: '',
  types: [],
  ports: [],
}

const statusesTemplate = {
  useAll: false,
}

const initialization = () => {
  outboundTag = void 0
  providerArr = void 0
  outboundsArr = void 0
  tempOutbound = void 0
  statuses = void 0
  tempOutbound = reactive( JSON.parse( JSON.stringify( tempOutboundTemplate ) ) )
  statuses = reactive( JSON.parse( JSON.stringify( statusesTemplate ) ) )
  outboundTag = ref('')
  providerArr = reactive([])
  outboundsArr = reactive([])
}

export {
  tempOutbound,
  statuses,
  outboundTag,
  providerArr,
  outboundsArr,
  initialization,
}