import { createApp } from 'vue'
import { registerSW } from 'virtual:pwa-register'
import App from './App.vue'
import router from './router'
import { applyTheme, getStoredTheme } from './lib/theme'
import './assets/index.css'

applyTheme(getStoredTheme())

registerSW({ immediate: true })

createApp(App).use(router).mount('#app')
