import { createRouter, createWebHistory } from 'vue-router'
import pfetch from 'pfetch'

import DisplayProviders from '../components/ClashApiPart/DisplayProviders/index.vue'
import CheckConnections from '../components/ClashApiPart/CheckConnections/index.vue'
const EditorVue = () => import( '../components/EditProxyProvider/Editor.vue' )
import PickupProxies from '../components/ClashApiPart/PickupProxies/index.vue'
import DisplayRules from '../components/ClashApiPart/DisplayRules/index.vue'
import OutboundProvidersList from '../components/OutboundProvidersList.vue'
import DnsServersList from '../components/EditDnsConfig/DnsServersList.vue'
import EditDnsServer from '../components/EditDnsConfig/EditDnsServer.vue'
import EditProxyProvider from '../components/EditProxyProvider/index.vue'
import EditDnsFakeIP from '../components/EditDnsConfig/DnsFakeIP.vue'
import CheckAuthorization from '../components/CheckAuthorization.vue'
import ClashApiCommon from '../components/ClashApiPart/index.vue'
import EditDnsIndex from '../components/EditDnsConfig/index.vue'
import SettingsOutside from '../components/SettingsOutside.vue'
import EditOutbound from '../components/EditOutbound/index.vue'
import EditMahoConfig from '../components/EditMahoConfig.vue'
import OutboundsList from '../components/OutboundsList.vue'
import EditLogConfig from '../components/EditLogConfig.vue'
import EditNtpConfig from '../components/EditNtpConfig.vue'
import SettingsList from '../components/SettingsList.vue'
import Index from '../components/Index/index.vue'
import BlankVue from '../App.vue'

const routes = [
  {
    name: 'checkAuthorization',
    path: '/auth',
    component: CheckAuthorization,
  },
  {
    name: 'index',
    path: '/',
    component: Index,
  },
  {
    path: '/settings',
    component: SettingsOutside,
    children: [
      {
        name: 'settings',
        path: '',
        component: SettingsList
      },
      {
        name: 'mahoConfig',
        path: 'maho',
        component: EditMahoConfig,
      },
      {
        name: 'log',
        path: 'log',
        component: EditLogConfig,
      },
      {
        name: 'ntp',
        path: 'ntp',
        component: EditNtpConfig,
      },
      {
        path: 'dns',
        component: BlankVue,
        children: [
          {
            name: 'dns',
            path: '',
            component: EditDnsIndex
          },
          {
            name: 'fakeip',
            path: '/fakeip',
            component: EditDnsFakeIP
          },
          {
            name: 'dnsServersList',
            path: '/servers',
            component: DnsServersList
          },
          {
            name: 'dnsServerDetail',
            path: '/servers/:id',
            component: EditDnsServer
          },
        ]
      },
      {
        name: 'outboundsList',
        path: 'outbounds',
        component: OutboundsList,
      },
      {
        name: 'outboundDetail',
        path: 'outbounds/:id',
        component: EditOutbound,
      },
      {
        name: 'proxyProvidersList',
        path: 'providers',
        component: OutboundProvidersList,
      },
      {
        name: 'providerDetail',
        path: 'proxy_providers/:id',
        component: EditProxyProvider,
      },
      {
        name: 'EditContext',
        path: 'editor/:id',
        component: EditorVue,
      },
    ]
  },
  {
    path: '/clash_api',
    component: ClashApiCommon,
    children: [
      {
        name: 'pickupProxies',
        path: 'proxies',
        component: PickupProxies,
        meta: { keepAlive: true }
      },
      {
        name: 'displayProviders',
        path: 'providers',
        component: DisplayProviders,
        meta: { keepAlive: true }
      },
      {
        name: 'displayDnsRules',
        path: 'rules/dns',
        component: DisplayRules,
        meta: { keepAlive: true, type: 'dns' }
      },
      {
        name: 'displayRouteRules',
        path: 'rules/route',
        component: DisplayRules,
        meta: { keepAlive: true, type: 'route' }
      },
      {
        name: 'checkConnections',
        path: 'connections',
        component: CheckConnections,
        meta: { keepAlive: true }
      },
      {
        path: 'rules',
        component: DisplayRules,
        beforeEnter: () => { return { name: 'displayDnsRules' } }
      },
      {
        path: 'rules/:pathMatch(.*)*',
        component: DisplayRules,
        beforeEnter: () => { return { name: 'displayDnsRules' } }
      }
    ]
  },
  {
    name: '404',
    path: '/:pathMatch(.*)*',
    component: Index,
    beforeEnter: () => { return { name: 'index' } }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior( to, from, savedPosition ) {
    if ( savedPosition ) return savedPosition
    return { top: 0 }
  },
})

router.beforeEach( ({ path }) => {
  if ( path === '/auth' ) return true
  const key = window.localStorage.getItem( 'key' )
  if ( ! key || key === '' ) return { name: 'checkAuthorization' }
  return pfetch.head( '/api',{ headers: { authorization: key } } )
  .then( () => true )
  .catch( ({ status, data, message }) => {
    if ( status === 401 || [ 'Invalid Authorization', 'Authorization Request' ].includes( data ) ) throw( '密钥校验失败' )
    if ( typeof data === 'string' ) throw( `神秘后端连接失败：${data}` )
    throw( `神秘后端连接失败：${message}` )
  } ).catch( e => {
    alert( `${e} 喵` )
    return { name: 'checkAuthorization' }
  } )
} )

export { router }