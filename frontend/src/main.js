import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import UserPage from './pages/UserPage.vue'
import AdminPage from './pages/AdminPage.vue'
import './styles.css'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/user' },
    { path: '/user', component: UserPage },
    { path: '/admin', component: AdminPage }
  ]
})

createApp(App).use(router).mount('#app')
