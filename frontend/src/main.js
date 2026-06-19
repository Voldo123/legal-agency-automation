import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import ru from 'element-plus/dist/locale/ru.mjs'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import '@/styles/theme.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'

import App from './App.vue'
import router from './router'
import { createPinia } from 'pinia'
import { useThemeStore } from '@/stores/theme'

const app = createApp(App)
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}
const pinia = createPinia()
app.use(pinia)
app.use(router)
app.use(ElementPlus, { locale: ru })
useThemeStore(pinia).hydrate()
app.mount('#app')
