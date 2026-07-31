// router/index.js (ví dụ minh họa — ghép phần này vào router thật của bạn)
import { createRouter, createWebHistory } from 'vue-router'

import AdminView from '../views/AdminView.vue'
import AdminLoginView from '../views/AdminLoginView.vue'
import DashboardView from '../views/DashboardView.vue'
import ProductManagementView from '../views/ProductManagementView.vue'
import OrderManagementView from '../views/OrderManagementView.vue'
import OrderDetailView from '../views/OrderDetailView.vue'
import CustomerManagementView from '../views/CustomerManagementView.vue'
import RevenueReportView from '../views/RevenueReportView.vue'
import CashierView from '../views/CashierView.vue'
import CreateOrderView from '../views/CreateOrderView.vue'
import NotFoundView from '../views/NotFoundView.vue'
import DeleteView from '../views/DeleteView.vue'
import OrderListView from '../views/OrderListView.vue'
import CashierOrderDetailView from '../views/CashierOrderDetailView.vue'


const routes = [
  // ... các route công khai (Home, Login, Checkout...) khai báo bên ngoài, không đụng tới

  // Trang đăng nhập admin — KHÔNG bọc AdminLayout, nên khai báo ngoài khối children
  {
    path: '/login',
    name: 'Login',
    component: AdminLoginView,
    meta: { title: 'Đăng nhập quản trị' }
  },
    {
    path: '/',
    name: 'DeleteRole',
    component: DeleteView
  },

  // Route cha "/admin" — mọi route con bên dưới sẽ tự động có AdminLayout
  {
    path: '/admin',
    component: AdminView,
    redirect: '/admin/dashboard', // vào "/admin" trần sẽ tự chuyển sang dashboard
    meta: { requiresAdminAuth: true }, // dùng cho navigation guard bên dưới
    children: [
      {
        path: 'dashboard',
        component: DashboardView,
        meta: { title: 'Tổng quan',requiresAdminAuth: true }
      },
      {
        path: 'products',
        component: ProductManagementView,
        meta: { title: 'Quản lý sản phẩm',requiresAdminAuth: true }
      },
      {
        path: 'orders',
        component: OrderManagementView,
        meta: { title: 'Quản lý đơn hàng',requiresAdminAuth: true }
      },
      {
        path: 'order-detail/:madon',
        name:'order-detail',
        component: OrderDetailView,
        meta: { title: 'Chi tiết đơn hàng',requiresAdminAuth: true }
      },
      {
        path: 'customers',
        component: CustomerManagementView,
        meta: { title: 'Quản lý khách hàng',requiresAdminAuth: true }
      },
      {
        path: 'revenue',
        component: RevenueReportView,
        meta: { title: 'Quản lý doanh thu',requiresAdminAuth: true }
      },
    ]
  },
  {
    path: '/cashier',
    name: 'Cashier',
    component: CashierView,
    redirect: '/cashier/create-order',
    meta: { requiresCashierAuth: true },
    children: [
      {
        path: 'create-order',
        name: 'CreateOder',
        component: CreateOrderView,
        meta: { requiresCashierAuth: true }
      },
      {
        path: 'order-list',
        name: 'OrderList',
        component: OrderListView,
        meta: { requiresCashierAuth: true }
      },
      {
        path: 'order-detail/:madon',
        name:'cashier-order-detail',
        component: CashierOrderDetailView,
        meta: { title: 'Chi tiết đơn hàng',requiresCashierAuth: true }
      }
      
    ]
  },
  {
    path: '/not-found',
    name: 'NotFound',
    component: NotFoundView,
  },

]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// Chặn truy cập toàn bộ khu vực /admin/* nếu chưa đăng nhập admin
router.beforeEach((to, from, next) => {
  const isAuthenticated = localStorage.getItem('isAuth') === "true"
  const isAdmin = localStorage.getItem('ADMIN') === "true"
  const isCashier = localStorage.getItem('STAFF') === "true"

  if (to.name === 'Login' && isAuthenticated) {
    // Nếu đã đăng nhập thì điều hướng theo role
    if (isAdmin) {
      next({ path: '/admin/dashboard' })
    } else if (isCashier) {
      next({ name:'Cashier' })
    } else {
      next({ name: 'DeleteRole' }) // fallback nếu không có role
    }
  } else if (to.meta.requiresAdminAuth) {
    // Route yêu cầu admin
    if (!isAuthenticated || !isAdmin) {
      next({ name: 'Login' })
    } else {
      next()
    }
  } else if (to.meta.requiresCashierAuth) {
    // Route yêu cầu cashier
    if (!isAuthenticated || !isCashier) {
      next({ name: 'Login' })
    } else {
      next()
    }
  } else {
    next()
  }
})

export default router