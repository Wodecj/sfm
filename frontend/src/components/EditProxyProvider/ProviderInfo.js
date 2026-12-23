import { reactive, ref } from 'vue'

let providerName = void 0
let nameArr = void 0
let providerArr = void 0
let outboundsArr = void 0
let tempProvider = void 0
let statuses = void 0

const tempProviderTemplate = {
  enabled: true,
  name: '',
  type: '',
  enable_healthcheck: false,
  healthcheck_url: '',
  healthcheck_interval: '',
  subLink: '',
  userAgent: '',
  timeout: '',
  interval: '',
  extra: {
    prefix: '',
    suffix: '',
    host: '',
    path: '',
    maxEarlyData: '',
    xray: false,
    trans: '',
    sni: '',
    insecure: false,
    dta: false,
    killHuoXing: false,
    uot: false,
    alterId: '',
    xudp: false,
    tfo: '',
    storeLastIP: '',
    strategy: '',
    detour: '',
  },
  subInfo: true,
  notice: ''
}

const statusesTemplate = {
  userAgent: false,
  timeout: false,
  useNotAll: true,
  extra: {
    prefix: false,
    suffix: false,
    host: false,
    path: false,
    maxEarlyData: false,
    sni: false,
    alterId: false
  },
}

const initialization = () => {
  providerName = void 0
  nameArr = void 0
  providerArr = void 0
  outboundsArr = void 0
  tempProvider = void 0
  statuses = void 0
  tempProvider = reactive( JSON.parse( JSON.stringify( tempProviderTemplate ) ) )
  statuses = reactive( JSON.parse( JSON.stringify( statusesTemplate ) ) )
  providerName = ref('')
  nameArr = reactive([])
  providerArr = reactive([])
  outboundsArr = reactive([])
}

export {
  tempProvider,
  statuses,
  providerName,
  nameArr,
  providerArr,
  outboundsArr,
  initialization,
}