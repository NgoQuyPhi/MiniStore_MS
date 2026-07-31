import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import LoginView from '../views/LoginView.vue'
import CheckoutView from '../views/CheckoutView.vue'
import ProfileView from '../views/ProfileView.vue'
import ChangePassword from '../views/ChangePassword.vue'
import RegisterView from '../views/RegisterView.vue'
import OrderDetailView from '../views/OrderDetailView.vue'

function isAuthenticated() {
  return !!localStorage.getItem('auth') // hoặc kiểm tra store
}


const routes = [
  {
    path: '/',
    name: 'Home',
    component: HomeView,
  },
  {
    path: '/login',
    name: 'Login',
    component: LoginView,
  },
  {
    path: '/checkout',
    name: 'Checkout',
    component: CheckoutView,
    meta: { requiresAuth: true } // đánh dấu cần đăng nhập
  },
  {
    path: '/profile',
    name: 'Profile',
    component: ProfileView,
    meta: { requiresAuth: true } // đánh dấu cần đăng nhập
  },
  {
    path: '/change-password',
    name: 'ChangePassword',
    component: ChangePassword,
    meta: { requiresAuth: true } // đánh dấu cần đăng nhập
  },
    {
    path: '/register',
    name: 'Register',
    component: RegisterView,
  },
  {
    path: '/profile/order-detail/:id',
    name: 'OrderDetail',
    component: OrderDetailView,
    meta: { requiresAuth: true } // đánh dấu cần đăng nhập
  }


]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to) => {
  if (to.meta.requiresAuth && !isAuthenticated()) {
    return { name: 'Login' } // trả về route cần chuyển hướng
  }
  return true // cho phép đi tiếp
})

export default router
