<script setup>
import { onMounted, ref,watch } from 'vue';
import { useRoute } from 'vue-router';
import AppHeaderCom from './components/AppHeaderCom.vue';
import { Logout,CheckAuthStatus } from './services/authService.js';
import { ChangePassword,Register } from './services/userService.js';
import { fetchAllProducts } from '../src/services/productService.js' 

import { Notyf } from 'notyf'
import 'notyf/notyf.min.css'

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



const route = useRoute()
const ProductsData = ref([])
const isAuth = ref(false)
const Session_id = ref('')
const userData = ref({})


onMounted(async () => {
  const productData = await fetchAllProducts()

  ProductsData.value = productData.products

  const checkAuth = await CheckAuthStatus()

  if(checkAuth.status === 'success') {
    isAuth.value = true
    Session_id.value = localStorage.getItem('session_id')

    userData.value = JSON.parse(localStorage.getItem('user'))
  } else {

    isAuth.value = false
    localStorage.removeItem('session_id')
    localStorage.removeItem('user')
    localStorage.removeItem('auth')

  }
})
watch(() => route.fullPath, () => { 
  const isAuthed = localStorage.getItem('auth')
    if(isAuthed) {
      isAuth.value = true
      Session_id.value = localStorage.getItem('session_id')
      userData.value = JSON.parse(localStorage.getItem('user'))
    } else {
      isAuth.value = false
      Session_id.value = ''
    }


})
</script>
<template>
    <AppHeaderCom
    :is-logged-in="isAuth"
    :user-name="userData.ho_ten"
    :-logout="Logout"
    />
    <RouterView
    :products="ProductsData"
    :isauth="isAuth"
    :session_id="Session_id"
    :user_data="userData"
    :popsuccess="PopSuccess"
    :poperror="PopError"
    :changepass="ChangePassword"
    :register="Register"/>
</template>


