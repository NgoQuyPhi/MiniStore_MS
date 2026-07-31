import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './style.css'
import App from './App.vue'
import router from './router'

const app = createApp(App)

// tạo pinia instance
const pinia = createPinia()

// gắn pinia và router vào app
app.use(pinia)
app.use(router)

app.mount('#app')


