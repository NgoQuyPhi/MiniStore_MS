<script setup>
import { useRouter } from 'vue-router';

const route = useRouter()

function LogoutAll() {
    console.log('Đăng xuất all')
  localStorage.removeItem('user')
  localStorage.removeItem('isAuth')
  localStorage.removeItem('ADMIN')
    localStorage.removeItem('STAFF')

  console.log("is auth",localStorage.getItem('isAuth'))
  console.log("ADMIN",localStorage.getItem('ADMIN'))
  console.log("STAFF",localStorage.getItem('STAFF'))

  route.push('/login')
}

</script>

<template>
    <button @click="LogoutAll">xoas</button>
</template>