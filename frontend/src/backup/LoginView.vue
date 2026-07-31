<template>
  <div class="login-container">
    <div class="login-left">
      <div class="login-illustration">🎁</div>
      <p>Welcome back! Log in to access your favorite products and exclusive deals.</p>
    </div>

    <div class="login-right">
      <div class="login-header">
        <h2>Welcome Back</h2>
        <p>Please enter your details to sign in</p>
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

        <div class="form-options">
          <label class="remember-me">
            <input type="checkbox" v-model="remember">
            <span>Remember me</span>
          </label>
          <router-link to="/forgot-password" class="forgot-password">Forgot Password?</router-link>
        </div>

        <button type="submit" class="login-btn" :disabled="isSubmitting">
      {{ isSubmitting ? 'Đang đăng nhập...' : 'Đăng nhập' }}
    </button>
      </form>

      <div class="divider">Or continue with</div>

      <div class="social-login">
        <button class="social-btn" @click="socialLogin('google')" title="Sign in with Google">🔍</button>
        <button class="social-btn" @click="socialLogin('facebook')" title="Sign in with Facebook">📘</button>
        <button class="social-btn" @click="socialLogin('apple')" title="Sign in with Apple">🍎</button>
      </div>

      <div class="signup-link">
        Don't have an account? 
        <router-link to="/sign-up">Sign up</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref,onMounted } from 'vue'
import axios from 'axios'
import { useRouter } from 'vue-router'
import { isAuthenticated } from '../stores/auth'

const email = ref('')
const password = ref('')
const remember = ref(false)
const router = useRouter()
const isSubmitting = ref(false)

function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms))
}

async function handleLogin() {
    isSubmitting.value = true
  try {
    const res = await axios.post('http://localhost:8090/auth/login', {
      email: email.value,
      password: password.value
    },{
      headers: {
        'Content-Type': 'application/json'
      }
    })
    

    // sleep 2s
    await sleep(2000)

    if (res.data.status === "success") {
      localStorage.setItem('session_id', res.data.session_id)
      localStorage.setItem('isAuthenticated',"true")
      localStorage.setItem('expiresAt', Date.now() + 3600000) // 1 giờ
      isAuthenticated.value = true
      console.log('Login success:', res.data)
      router.push('/') // quay về trang chủ
    } else {
      alert('Đăng nhập thất bại!')
      isSubmitting.value = false // bật lại nút
    }
  } catch (err) {
    console.error('Login failed:', err)
    alert('Có lỗi xảy ra khi đăng nhập!')
    isSubmitting.value = false // bật lại nút
  }
}



function socialLogin(provider) {
  console.log(`Login with ${provider}`)
  // gọi API login với provider tương ứng
}
</script>

<style scoped>
@import 'C:\Users\ngoqu\Mini-Store_MS\frontend\src\static\login.css';
</style>
