<script setup>
import CashierLayout from '../component/CashierLayout.vue'
import { Notyf } from 'notyf'
import 'notyf/notyf.min.css'
import { onMounted,ref } from 'vue'
import { useRouter } from 'vue-router'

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
const StaffName = ref('')

onMounted(() => {
  StaffName.value = localStorage.getItem("STAFFname")
 })

const route = useRouter()
function handleLogout() {

  console.log('Đăng xuất admin')
  localStorage.removeItem('user')
  localStorage.removeItem('isAuth')
  localStorage.removeItem('ADMIN')
  console.log("is auth",localStorage.getItem('isAuth'))
  console.log("ADMIN",localStorage.getItem('ADMIN'))
  console.log("STAFF",localStorage.getItem('STAFF'))
  route.push('/login')
}
</script>

<template>
  <CashierLayout
  :staff-name="StaffName"
  @logout="handleLogout">
    <RouterView 
    :-notice-error="PopError"
    :-notice-success="PopSuccess"/>
  </CashierLayout>

</template>