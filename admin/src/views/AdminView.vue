<template>
  <AdminLayout
  :-notice-success="PopSuccess"
  :admin-name="AdminData"
  @logout="handleLogout">
    <RouterView 
    :-notice-error="PopError"
    :-notice-success="PopSuccess"/>
  </AdminLayout>
</template>

<script setup>
// Đây là component ĐƯỢC GẮN VÀO ROUTE CHA "/admin" trong router (xem router.config.example.js).
// Nhiệm vụ duy nhất của nó: hiển thị AdminLayout (sidebar + topbar) cố định,
// và đặt <RouterView /> vào đúng chỗ để các route con (dashboard, products, orders...)
// được render vào khu vực nội dung bên trong layout.
//
// KHÔNG import hay hiển thị trực tiếp DashboardView/ProductManagementView ở đây nữa —
// Vue Router sẽ tự làm việc đó dựa theo URL hiện tại.

import AdminLayout from '../component/AdminLayout.vue'
import { Notyf } from 'notyf'
import 'notyf/notyf.min.css'
import { onMounted, ref } from 'vue'

import { useRouter } from 'vue-router'

const route = useRouter()

const AdminData = ref('')



onMounted( () => {

  AdminData.value = localStorage.getItem('ADMINname')
  
})

// Khởi tạo đối tượng Notyf
const notyf = new Notyf({
  duration: 3000, // thời gian hiển thị (ms)
  position: { x: 'right', y: 'top' } // vị trí toast
})

function PopSuccess(string) {
  notyf.success(string)
}

function PopError(string) {
  notyf.error(string)
}

function handleLogout() {

  console.log('Đăng xuất admin')
  localStorage.removeItem('user')
  localStorage.removeItem('isAuth')
  localStorage.removeItem('ADMIN')
  console.log("is auth",localStorage.getItem('isAuth'))
  console.log("ADMIN",localStorage.getItem('ADMIN'))
  console.log("STAFF",localStorage.getItem('STAFF'))
  route.push({ name: 'Login' })
}
</script>