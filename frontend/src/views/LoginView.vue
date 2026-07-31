<script setup>
import { ref } from 'vue'
import axios from 'axios'
import { useRouter } from 'vue-router'
import AppHeaderCom from '../components/AppHeaderCom.vue'
import { Login, GetUserData } from '../services/authService.js'


const email = ref('')
const password = ref('')
const remember = ref(false)
const router = useRouter()
const isSubmitting = ref(false)
const props = defineProps({
  products:{type:Array,required:true},
  isauth:{type :Boolean, required:true},
  session_id:{type:String, default: ''},
  user_data:{type:Object},
  popsuccess:{type:Function},
  poperror:{type:Function},
  changepass:{type:Function, default : null},
})

function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms))
}

async function handleLogin() {
    isSubmitting.value = true

    const data = await Login(email.value,password.value)

    if(data.status === 'success') {
      localStorage.setItem('auth', true)
      localStorage.setItem('session_id',data.session_id)
      const userData = await GetUserData()
      if(userData.status === 'success'){
        localStorage.setItem('user',JSON.stringify(userData.user))
        props.popsuccess('Đăng nhập thành công')
        await sleep(2000)
        router.push('/')
      } else {
        props.poperror(userData.error)
        isSubmitting.value = false
      }
    } else {
      props.poperror(data.error)
      await sleep(1000)
      isSubmitting.value = false
    }

    
}



</script>

<template>
  <div class="login-container">
    <div class="login-left">
      <div class="login-illustration">🎁</div>
      <p>Chào mừng quay trở lại! Đăng nhập để truy cập những sản phẩm được ưa thích và nhận những ưu đãi độc quyền.</p>
    </div>

    <div class="login-right">
      <div class="login-header">
        <h2>Chào mừng quay trở lại</h2>
        <p>Nhập đầy đủ thông tin của bạn để đăng nhập</p>
      </div>

      <form @submit.prevent="handleLogin">
        <div class="form-group">
          <label for="email">Email Address</label>
          <input 
            type="email" 
            id="email" 
            v-model="email"
            placeholder="Enter your email"
            required
          >
        </div>

        <div class="form-group">
          <label for="password">Password</label>
          <input 
            type="password" 
            id="pass" 
            v-model="password"
            placeholder="Enter your password"
            required
          >
        </div>


        <button type="submit" class="login-btn" :disabled="isSubmitting">
      {{ isSubmitting ? 'Đang đăng nhập...' : 'Đăng nhập' }}
    </button>
      </form>

      <div class="signup-link">
        Bạn chưa có tài khoản? 
        <router-link to="/register">Đăng kí ngay</router-link>
      </div>
    </div>
  </div>
</template>

<style scoped>
@import 'C:\Users\ngoqu\Mini-Store_MS\frontend\src\static\login.css';
</style>