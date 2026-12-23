import { createApp } from 'vue'
import './style.css'
import './personalize.css'
import App from './App.vue'
import { router } from './routes/index.js'
import { initPersonalize } from './personalize.js'

const app = createApp(App)
app.use(router)
app.mount('#app')
initPersonalize()
