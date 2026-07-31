<template>
  <div class="admin-login">
    <div class="panel">
      <div class="brand">
        <span class="brand-mark">🛍️</span>
        <span class="brand-name">Tiện Đây</span>
      </div>

      <div class="card">
        <header class="card-head">
          <h1>Đăng nhập quản trị</h1>
          <p>Khu vực dành riêng cho quản trị viên cửa hàng.</p>
        </header>

        <form @submit.prevent="handleSubmit">
          <label class="field">
            <span>Email</span>
            <input
              type="text"
              v-model.trim="form.email"
              placeholder="admin@tienday.vn"
              :class="{ invalid: errors.email }"
              @input="errors.email = ''; submitError = ''"
              autocomplete="email"
              autofocus
            />
            <span v-if="errors.email" class="field-error">{{ errors.email }}</span>
          </label>

          <label class="field">
            <span>Mật khẩu</span>
            <div class="input-wrap">
              <input
                :type="showPassword ? 'text' : 'password'"
                v-model="form.password"
                placeholder="Nhập mật khẩu"
                :class="{ invalid: errors.password }"
                @input="errors.password = ''; submitError = ''"
                autocomplete="current-password"
              />
              <button type="button" class="toggle-eye" @click="showPassword = !showPassword" tabindex="-1">
                {{ showPassword ? '🙈' : '👁️' }}
              </button>
            </div>
            <span v-if="errors.password" class="field-error">{{ errors.password }}</span>
          </label>

          <p v-if="submitError" class="submit-error">{{ submitError }}</p>

          <button type="submit" class="submit-btn" :disabled="submitting">
            {{ submitting ? 'Đang đăng nhập...' : 'Đăng nhập' }}
          </button>
        </form>
      </div>

      <p class="footnote">Chỉ nhân viên được cấp quyền mới có thể truy cập khu vực này.</p>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { AdminLogin } from '../services/adminService'
import AdminLayout from '../component/AdminLayout.vue'
import { useRouter } from 'vue-router'
import { Notyf } from 'notyf'
import 'notyf/notyf.min.css'

const route = useRouter()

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

const props = defineProps({
  // Hàm gọi API đăng nhập admin thật, nên trả về Promise, throw Error nếu sai thông tin
  onLogin: {
    type: Function,
    default: null
  }
})

const emit = defineEmits(['logged-in', 'forgot-password'])

const form = reactive({
  email: '',
  password: ''
})

const errors = reactive({
  email: '',
  password: ''
})

const rememberMe = ref(false)
const showPassword = ref(false)
const submitting = ref(false)
const submitError = ref('')

function validate() {
  let valid = true
  if (!form.email.trim()) {
    errors.email = 'Vui lòng nhập email.'
    valid = false
  }
  if (!form.password) {
    errors.password = 'Vui lòng nhập mật khẩu.'
    valid = false
  }
  return valid
}

function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms))
}

async function handleSubmit() {
  submitError.value = ''
  submitting.value = true
  if (!validate()) return
  const loginData = await AdminLogin({email:form.email,password:form.password})

  if(loginData.status === 'failed') {
    PopError(loginData.error)
    await sleep(1000)
    submitting.value = false
  } else {
    if(loginData.user.vai_tro === 'ADMIN') {
      console.log(loginData.user.vai_tro)
      localStorage.setItem(loginData.user.vai_tro , "true")
      localStorage.setItem((loginData.user.vai_tro + "name"),loginData.user.ho_ten)
      localStorage.setItem('isAuth',"true")
      PopSuccess(loginData.message)
      await sleep(1000)
      route.push('/admin')
    } else {
      console.log(loginData.user.vai_tro)
      localStorage.setItem(loginData.user.vai_tro , "true")
      localStorage.setItem((loginData.user.vai_tro + "name"),loginData.user.ho_ten)
      localStorage.setItem('isAuth',"true")
      PopSuccess(loginData.message)
      await sleep(1000)
      route.push('/cashier/create-order')
    }
  }
}
</script>

<style scoped>
.admin-login {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;
  --dark: #201F1D;

  min-height: 100vh;
  background: var(--dark);
  background-image:
    radial-gradient(circle at 15% 20%, rgba(199, 112, 42, 0.16), transparent 45%),
    radial-gradient(circle at 85% 80%, rgba(199, 112, 42, 0.10), transparent 45%);
  font-family: 'Inter', sans-serif;
  color: var(--ink);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
}

.panel {
  width: 100%;
  max-width: 400px;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 22px;
}

.brand-mark { font-size: 24px; }

.brand-name {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 19px;
  color: #EDE9E2;
}

.card {
  width: 100%;
  background: var(--panel);
  border-radius: 20px;
  padding: 30px;
  box-shadow: 0 30px 70px -20px rgba(0, 0, 0, 0.5);
}

.card-head { margin-bottom: 22px; }

.card-head h1 {
  font-family: 'Fraunces', serif;
  font-weight: 700;
  font-size: 22px;
  letter-spacing: -0.01em;
}

.card-head p {
  margin-top: 6px;
  font-size: 13px;
  color: var(--muted);
}

form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--muted);
}

.field input {
  font-family: 'Inter', sans-serif;
  font-size: 14px;
  color: var(--ink);
  padding: 11px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  outline: none;
  transition: border-color .15s ease, background .15s ease;
  width: 100%;
}
.field input:focus { border-color: var(--amber); background: var(--panel); }
.field input.invalid { border-color: #C0504D; background: #FBEAEA; }
.field input::placeholder { color: #B7AF9F; }

.input-wrap {
  position: relative;
  display: flex;
  align-items: center;
}
.input-wrap input { padding-right: 40px; }

.toggle-eye {
  position: absolute;
  right: 8px;
  background: none;
  border: none;
  cursor: pointer;
  font-size: 15px;
  padding: 4px;
  line-height: 1;
}

.field-error {
  font-size: 12px;
  color: #B33A3A;
}

.row-between {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.remember {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--muted);
  cursor: pointer;
}

.remember input {
  accent-color: var(--amber);
}

.forgot-link {
  font-size: 13px;
  color: var(--amber);
  text-decoration: underline;
  text-underline-offset: 2px;
}

.submit-error {
  font-size: 13px;
  color: #B33A3A;
  background: #FBEAEA;
  border: 1px solid #E9C6C6;
  border-radius: 10px;
  padding: 10px 14px;
}

.submit-btn {
  padding: 13px;
  border: none;
  border-radius: 12px;
  background: var(--ink);
  color: var(--paper);
  font-size: 14.5px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease, transform .1s ease;
}
.submit-btn:hover:not(:disabled) { background: var(--amber); }
.submit-btn:active:not(:disabled) { transform: scale(0.99); }
.submit-btn:disabled { background: var(--line); color: var(--muted); cursor: not-allowed; }

.footnote {
  margin-top: 20px;
  font-size: 12px;
  color: #8B857A;
  text-align: center;
}
</style>
