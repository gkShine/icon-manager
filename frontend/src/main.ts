import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import router from './router'
import { registerUiIcons } from './composables/uiIcons'
import { permDirective } from './directives/perm'
import { i18n } from './i18n'
import './styles.css'

registerUiIcons()

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(ElementPlus)
app.use(i18n)
app.directive('perm', permDirective)
app.mount('#app')