<template>
  <div class="register-view">
    <div class="wrap">
      <div class="card">
        <header class="card-head">
          <h1>Tạo tài khoản</h1>
          <p>Điền thông tin bên dưới để bắt đầu.</p>
        </header>

        <form @submit.prevent="handleSubmit">
          <label class="field">
            <span>Họ và tên</span>
            <input
              type="text"
              v-model.trim="form.fullName"
              placeholder="Nguyễn Văn A"
              :class="{ invalid: errors.fullName }"
              @input="errors.fullName = ''"
              autocomplete="name"
            />
            <span v-if="errors.fullName" class="field-error">{{ errors.fullName }}</span>
          </label>

          <label class="field">
            <span>Email</span>
            <input
              type="email"
              v-model.trim="form.email"
              placeholder="ban@email.com"
              :class="{ invalid: errors.email }"
              @input="errors.email = ''"
              autocomplete="email"
            />
            <span v-if="errors.email" class="field-error">{{ errors.email }}</span>
          </label>

          <label class="field">
            <span>Số điện thoại</span>
            <input
              type="tel"
              v-model.trim="form.phone"
              placeholder="09xx xxx xxx"
              :class="{ invalid: errors.phone }"
              @input="errors.phone = ''"
              autocomplete="tel"
            />
            <span v-if="errors.phone" class="field-error">{{ errors.phone }}</span>
          </label>

          <label class="field">
            <span>Mật khẩu</span>
            <div class="input-wrap">
              <input
                :type="showPassword ? 'text' : 'password'"
                v-model="form.password"
                placeholder="Ít nhất 8 ký tự"
                :class="{ invalid: errors.password }"
                @input="errors.password = ''"
                autocomplete="new-password"
              />
              <button type="button" class="toggle-eye" @click="showPassword = !showPassword" tabindex="-1">
                {{ showPassword ? '🙈' : '👁️' }}
              </button>
            </div>

            <div class="strength" v-if="form.password">
              <div class="strength-bar">
                <span
                  v-for="i in 4"
                  :key="i"
                  class="segment"
                  :style="{ background: i <= strengthScore ? strengthColor : undefined }"
                ></span>
              </div>
              <span class="strength-label" :style="{ color: strengthColor }">{{ strengthLabel }}</span>
            </div>

            <span v-if="errors.password" class="field-error">{{ errors.password }}</span>
          </label>

          <label class="field">
            <span>Nhập lại mật khẩu</span>
            <div class="input-wrap">
              <input
                :type="showConfirm ? 'text' : 'password'"
                v-model="form.confirmPassword"
                placeholder="Nhập lại mật khẩu"
                :class="{ invalid: errors.confirmPassword }"
                @input="errors.confirmPassword = ''"
                autocomplete="new-password"
              />
              <button type="button" class="toggle-eye" @click="showConfirm = !showConfirm" tabindex="-1">
                {{ showConfirm ? '🙈' : '👁️' }}
              </button>
            </div>
            <span v-if="errors.confirmPassword" class="field-error">{{ errors.confirmPassword }}</span>
          </label>

          <label class="terms">
            <input type="checkbox" v-model="agreeTerms" @change="errors.terms = ''" />
            <span>
              Tôi đồng ý với <a href="#" @click.prevent>Điều khoản dịch vụ</a> và
              <a href="#" @click.prevent>Chính sách bảo mật</a>.
            </span>
          </label>
          <span v-if="errors.terms" class="field-error">{{ errors.terms }}</span>

          <p v-if="submitError" class="submit-error">{{ submitError }}</p>

          <button type="submit" class="submit-btn" :disabled="submitting">
            {{ submitting ? 'Đang tạo tài khoản...' : 'Đăng ký' }}
          </button>
        </form>

        <p class="switch-link">
          Đã có tài khoản?
          <a href="#" @click.prevent="$emit('go-login')">Đăng nhập</a>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, computed } from 'vue'
import { useRouter } from 'vue-router'

const route = useRouter()

const props = defineProps({

  popsuccess:{type:Function},
  poperror:{type:Function},
  register:{type:Function, default : null},
})


const form = reactive({
  fullName: '',
  email: '',
  phone: '',
  password: '',
  confirmPassword: ''
})

const errors = reactive({
  fullName: '',
  email: '',
  phone: '',
  password: '',
  confirmPassword: '',
  terms: ''
})

const agreeTerms = ref(false)
const showPassword = ref(false)
const showConfirm = ref(false)
const submitting = ref(false)
const submitError = ref('')

const strengthScore = computed(() => {
  const p = form.password
  let score = 0
  if (p.length >= 6) score++
  if (p.length >= 8) score++
  if (/[a-z]/.test(p) && /[A-Z]/.test(p)) score++
  if (/\d/.test(p) && p.length >= 10) score++
  return Math.min(score, 4)
})

const strengthLabel = computed(() => ['Rất yếu', 'Yếu', 'Trung bình', 'Khá mạnh', 'Mạnh'][strengthScore.value])
const strengthColor = computed(() => ['#B33A3A', '#C7702A', '#D9A441', '#7C9473', '#6B7F5B'][strengthScore.value])

function validate() {
  let valid = true
  submitError.value = ''

  if (!form.fullName.trim()) {
    errors.fullName = 'Vui lòng nhập họ tên.'
    valid = false
  }

  if (!form.email.trim()) {
    errors.email = 'Vui lòng nhập email.'
    valid = false
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email.trim())) {
    errors.email = 'Email không hợp lệ.'
    valid = false
  }

  const phoneDigits = form.phone.replace(/\s+/g, '')
  if (!phoneDigits) {
    errors.phone = 'Vui lòng nhập số điện thoại.'
    valid = false
  } else if (!/^0\d{9,10}$/.test(phoneDigits)) {
    errors.phone = 'Số điện thoại không hợp lệ.'
    valid = false
  }

  if (!form.password) {
    errors.password = 'Vui lòng nhập mật khẩu.'
    valid = false
  } else if (form.password.length < 8) {
    errors.password = 'Mật khẩu cần ít nhất 8 ký tự.'
    valid = false
  }

  if (!form.confirmPassword) {
    errors.confirmPassword = 'Vui lòng nhập lại mật khẩu.'
    valid = false
  } else if (form.confirmPassword !== form.password) {
    errors.confirmPassword = 'Mật khẩu nhập lại không khớp.'
    valid = false
  }

  if (!agreeTerms.value) {
    errors.terms = 'Bạn cần đồng ý với điều khoản để tiếp tục.'
    valid = false
  }

  return valid
}

function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms))
}

async function handleSubmit() {
  if (!validate()) return

  const payload = {
    ho_ten: form.fullName,
    email: form.email,
    so_dien_thoai: form.phone,
    mat_khau: form.password
  }

  submitting.value = true
  submitError.value = ''

  const data = await props.register(payload) 

  console.log(data)

  if(data.status === 'success') {
    props.popsuccess(data.message) 
    await sleep(1000)
    route.push('/')
  } else {
    props.poperror(data.error)
    submitting.value = false
  }

}
</script>

<style scoped>
.register-view {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;

  min-height: 100vh;
  background: var(--paper);
  font-family: 'Inter', sans-serif;
  color: var(--ink);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
}

.wrap {
  width: 100%;
  max-width: 420px;
}

.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 20px;
  padding: 30px;
}

.card-head {
  margin-bottom: 22px;
}

.card-head h1 {
  font-family: 'Fraunces', serif;
  font-weight: 700;
  font-size: 26px;
  letter-spacing: -0.01em;
}

.card-head p {
  margin-top: 6px;
  font-size: 13.5px;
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

.strength {
  display: flex;
  align-items: center;
  gap: 10px;
}

.strength-bar {
  display: flex;
  gap: 4px;
  flex: 1;
}

.segment {
  height: 5px;
  flex: 1;
  border-radius: 3px;
  background: var(--line);
  transition: background .2s ease;
}

.strength-label {
  font-size: 12px;
  font-weight: 600;
  flex-shrink: 0;
}

.terms {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  font-size: 12.5px;
  color: var(--muted);
  cursor: pointer;
  line-height: 1.5;
}

.terms input {
  margin-top: 2px;
  flex-shrink: 0;
  accent-color: var(--amber);
}

.terms a {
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

.switch-link {
  text-align: center;
  margin-top: 18px;
  font-size: 13.5px;
  color: var(--muted);
}

.switch-link a {
  color: var(--amber);
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 2px;
}
</style>
