<template>
  <header>
    <RouterLink to="/" class="brand-info">
    <img :src="logo" alt="Brand Logo">
    <h2>Tiện Đây</h2>
    </RouterLink> 
    

    <div  class="user-info">
      <button class="btn-login" v-if="!isLoggedIn" @click="goToLogin">Đăng nhập</button>
      
      <!-- Bọc icon người dùng để hover được cả icon lẫn popup -->
      <div v-else
           class="user-menu-wrapper"
           @mouseenter="showUserMenu = true"
           @mouseleave="showUserMenu = false">
        <span class="user-icon">👤</span>

        <Transition name="pop">
          <div class="user-popup" v-if="showUserMenu">
            
            <ul>
              <li><span>Xin Chào {{ props.userName }}</span></li>
              <li>
                <router-link to="/profile">Trang cá nhân</router-link>
              </li>
              <li>
                <RouterLink to="/change-password">Đổi Mật Khẩu</RouterLink>
              </li>
              <li @click="logout">Đăng xuất</li>
            </ul>
          </div>
        </Transition>
      </div>
    </div>
  </header>
</template>

<script setup>
import { ref,onMounted } from 'vue'
import logo from '../assets/logo.png'
import { RouterLink, useRouter } from 'vue-router'
import axios from 'axios'


const router = useRouter()

const props = defineProps({
  cart: {
    type: Number,
    default: 0
  },
  isLoggedIn: {
    type: Boolean,
    default: false
  },
  userName: {
    type:String,
    default: '__'
  },
    Logout: {
    type: Function,
    required: true
  }
})
function goToLogin() {
  router.push('login')
}

// state điều khiển popup menu người dùng
const showUserMenu = ref(false)

function goSettings() {
  router.push('settings')
  showUserMenu.value = false
}

function logout() {
  props.Logout()
  localStorage.removeItem('session_id')
  localStorage.removeItem('auth')
  localStorage.removeItem('user')
  showUserMenu.value = false
  router.push('/login')
}


</script>

<style scoped>
header {
  display: flex;
  align-items: center;
  justify-content: space-evenly;
  padding: 10px;
  background-color: #f7f7f7;
  width: 100%;
  border-bottom: 1px solid black;
}

.brand-info {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;   /* bỏ gạch chân mặc định của <a> */
  color: inherit;          /* h2 không bị nhuộm màu xanh mặc định của link */
  cursor: pointer;
  transition: opacity .15s ease;
}

.brand-info:hover {
  opacity: 0.8;
}

.brand-info img {
  height: 50px;
  width: 50px;
}

.brand-info h2 {
  font-family: 'Fraunces', serif;   /* nếu bạn đã dùng font này ở nơi khác, giữ đồng bộ */
  font-weight: 600;
  font-size: 18px;
  color: var(--ink, #1C1B1A);
  white-space: nowrap;
}

/* Focus rõ ràng khi dùng bàn phím Tab, không bỏ hẳn outline vì ảnh hưởng accessibility */
.brand-info:focus-visible {
  outline: 2px solid var(--amber, #C7702A);
  outline-offset: 4px;
  border-radius: 6px;
}


/* CSS */
.btn-login {
  align-items: center;
  appearance: none;
  background-color: #fff;
  border-radius: 24px;
  border-style: none;
  box-shadow: rgba(0, 0, 0, .2) 0 3px 5px -1px,rgba(0, 0, 0, .14) 0 6px 10px 0,rgba(0, 0, 0, .12) 0 1px 18px 0;
  box-sizing: border-box;
  color: #3c4043;
  cursor: pointer;
  display: inline-flex;
  fill: currentcolor;
  font-family: "Google Sans",Roboto,Arial,sans-serif;
  font-size: 14px;
  font-weight: 500;
  height: 48px;
  justify-content: center;
  letter-spacing: .25px;
  line-height: normal;
  max-width: 100%;
  overflow: visible;
  padding: 2px 24px;
  position: relative;
  text-align: center;
  text-transform: none;
  transition: box-shadow 280ms cubic-bezier(.4, 0, .2, 1),opacity 15ms linear 30ms,transform 270ms cubic-bezier(0, 0, .2, 1) 0ms;
  user-select: none;
  -webkit-user-select: none;
  touch-action: manipulation;
  width: auto;
  will-change: transform,opacity;
  z-index: 0;
}

.btn-login:hover {
  background: #F6F9FE;
  color: #174ea6;
}

.btn-login:active {
  box-shadow: 0 4px 4px 0 rgb(60 64 67 / 30%), 0 8px 12px 6px rgb(60 64 67 / 15%);
  outline: none;
}

.btn-login:focus {
  outline: none;
  border: 2px solid #4285f4;
}

.btn-login:not(:disabled) {
  box-shadow: rgba(60, 64, 67, .3) 0 1px 3px 0, rgba(60, 64, 67, .15) 0 4px 8px 3px;
}

.btn-login:not(:disabled):hover {
  box-shadow: rgba(60, 64, 67, .3) 0 2px 3px 0, rgba(60, 64, 67, .15) 0 6px 10px 4px;
}

.btn-login:not(:disabled):focus {
  box-shadow: rgba(60, 64, 67, .3) 0 1px 3px 0, rgba(60, 64, 67, .15) 0 4px 8px 3px;
}

.btn-login:not(:disabled):active {
  box-shadow: rgba(60, 64, 67, .3) 0 4px 4px 0, rgba(60, 64, 67, .15) 0 8px 12px 6px;
}

.btn-login:disabled {
  box-shadow: rgba(60, 64, 67, .3) 0 1px 3px 0, rgba(60, 64, 67, .15) 0 4px 8px 3px;
}

.user-info {
  margin-right: 20px;
}


/* --- Popup menu người dùng --- */
.user-menu-wrapper {
  position: relative;
  display: inline-flex;
  align-items: center;
}

.user-icon {
  cursor: pointer;
  font-size: 30px;
}

.user-popup {
  position: absolute;
  top: 100%;
  right: -100px;
  margin-top: 8px;
  background: #fff;
  border: 1px solid #ddd;
  border-radius: 10px;
  box-shadow: 0 12px 30px -10px rgba(0, 0, 0, 0.2);
  min-width: 160px;
  z-index: 100;
}

/* vùng đệm vô hình để không bị mất hover khi di chuột
   từ icon xuống popup qua khoảng margin-top */
.user-popup::before {
  content: '';
  position: absolute;
  top: -8px;
  left: 0;
  right: 0;
  height: 8px;
}
.user-popup span {
  padding: 10px 12px 10px 10px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  white-space: nowrap;
  color: #333;
}

.user-popup ul {
  list-style: none;
  margin: 0;
  padding: 6px;
}

.user-popup li {
  padding: 10px 12px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  white-space: nowrap;
  color: #333;
}
.user-popup li:hover {
  background: #f0dcc9;
}

.pop-enter-active, .pop-leave-active {
  transition: opacity .15s ease, transform .15s ease;
}
.pop-enter-from, .pop-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

</style>