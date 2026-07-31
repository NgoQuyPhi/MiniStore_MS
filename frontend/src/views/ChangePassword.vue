<template>
  <div class="change-password">
    <div class="wrap">
      <header class="page-head">
        <h1>Đổi mật khẩu</h1>
        <p>Đặt mật khẩu mới, khác với mật khẩu hiện tại để bảo vệ tài khoản của bạn.</p>
      </header>

      <form class="card" @submit.prevent="handleSubmit">
        <label class="field">
          <span>Mật khẩu hiện tại</span>
          <div class="input-wrap">
            <input
              :type="showCurrent ? 'text' : 'password'"
              v-model="form.currentPassword"
              placeholder="Nhập mật khẩu hiện tại"
              :class="{ invalid: errors.currentPassword }"
              @input="errors.currentPassword = ''; submitError = ''"
              autocomplete="current-password"
            />
            <button type="button" class="toggle-eye" @click="showCurrent = !showCurrent" tabindex="-1">
              {{ showCurrent ? '🙈' : '👁️' }}
            </button>
          </div>
          <span v-if="errors.currentPassword" class="field-error">{{ errors.currentPassword }}</span>
        </label>

        <label class="field">
          <span>Mật khẩu mới</span>
          <div class="input-wrap">
            <input
              :type="showNew ? 'text' : 'password'"
              v-model="form.newPassword"
              placeholder="Ít nhất 8 ký tự"
              :class="{ invalid: errors.newPassword }"
              @input="errors.newPassword = ''"
              autocomplete="new-password"
            />
            <button type="button" class="toggle-eye" @click="showNew = !showNew" tabindex="-1">
              {{ showNew ? '🙈' : '👁️' }}
            </button>
          </div>

          <!-- Thanh đánh giá độ mạnh mật khẩu -->
          <div class="strength" v-if="form.newPassword">
            <div class="strength-bar">
              <span
                v-for="i in 4"
                :key="i"
                class="segment"
                :class="{ filled: i <= strengthScore }"
                :style="{ background: i <= strengthScore ? strengthColor : undefined }"
              ></span>
            </div>
            <span class="strength-label" :style="{ color: strengthColor }">{{ strengthLabel }}</span>
          </div>

          <span v-if="errors.newPassword" class="field-error">{{ errors.newPassword }}</span>
        </label>

        <label class="field">
          <span>Xác nhận mật khẩu mới</span>
          <div class="input-wrap">
            <input
              :type="showConfirm ? 'text' : 'password'"
              v-model="form.confirmPassword"
              placeholder="Nhập lại mật khẩu mới"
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

        <ul class="rules">
          <li :class="{ met: rules.length }"><span class="tick">{{ rules.length ? '✓' : '·' }}</span> Ít nhất 8 ký tự</li>
          <li :class="{ met: rules.upperLower }"><span class="tick">{{ rules.upperLower ? '✓' : '·' }}</span> Có chữ hoa và chữ thường</li>
          <li :class="{ met: rules.number }"><span class="tick">{{ rules.number ? '✓' : '·' }}</span> Có ít nhất 1 số</li>
        </ul>

        <p v-if="submitError" class="submit-error">{{ submitError }}</p>
        <p v-if="successMsg" class="submit-success">{{ successMsg }}</p>

        <button type="submit" class="submit-btn" :disabled="saving">
          {{ saving ? 'Đang cập nhật...' : 'Cập nhật mật khẩu' }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, computed } from 'vue'

const props = defineProps({
  popsuccess:{type:Function},
  poperror:{type:Function},
  changepass:{type:Function, default : null},
})



const form = reactive({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const errors = reactive({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const showCurrent = ref(false)
const showNew = ref(false)
const showConfirm = ref(false)
const saving = ref(false)
const submitError = ref('')
const successMsg = ref('')

const rules = computed(() => ({
  length: form.newPassword.length >= 8,
  upperLower: /[a-z]/.test(form.newPassword) && /[A-Z]/.test(form.newPassword),
  number: /\d/.test(form.newPassword)
}))

const strengthScore = computed(() => {
  const r = rules.value
  let score = 0
  if (form.newPassword.length >= 6) score++
  if (r.length) score++
  if (r.upperLower) score++
  if (r.number && form.newPassword.length >= 10) score++
  return Math.min(score, 4)
})

const strengthLabel = computed(() => {
  return ['Rất yếu', 'Yếu', 'Trung bình', 'Khá mạnh', 'Mạnh'][strengthScore.value]
})

const strengthColor = computed(() => {
  return ['#B33A3A', '#C7702A', '#D9A441', '#7C9473', '#6B7F5B'][strengthScore.value]
})

function validate() {
  let valid = true
  submitError.value = ''
  successMsg.value = ''

  if (!form.currentPassword) {
    errors.currentPassword = 'Vui lòng nhập mật khẩu hiện tại.'
    valid = false
  }

  if (!form.newPassword) {
    errors.newPassword = 'Vui lòng nhập mật khẩu mới.'
    valid = false
  } else if (form.newPassword.length < 8) {
    errors.newPassword = 'Mật khẩu mới cần ít nhất 8 ký tự.'
    valid = false
  } else if (form.newPassword === form.currentPassword) {
    errors.newPassword = 'Mật khẩu mới phải khác mật khẩu hiện tại.'
    valid = false
  }

  if (!form.confirmPassword) {
    errors.confirmPassword = 'Vui lòng xác nhận mật khẩu mới.'
    valid = false
  } else if (form.confirmPassword !== form.newPassword) {
    errors.confirmPassword = 'Mật khẩu xác nhận không khớp.'
    valid = false
  }

  return valid
}

async function handleSubmit() {
  if (!validate()) return

  const payload = {
    mat_khau_cu: form.currentPassword,
    mat_khau_moi: form.newPassword
  }

  console.log(payload)

  const data = await props.changepass(payload)

  if(data.status === 'success') {
    props.popsuccess(data.message)
    resetForm()
  } else {
    props.poperror(data.error)
  }


}

function resetForm() {
  form.currentPassword = ''
  form.newPassword = ''
  form.confirmPassword = ''
}
</script>

<style scoped>
.change-password {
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
  padding: 48px 20px;
  display: flex;
  justify-content: center;
}

.wrap {
  width: 100%;
  max-width: 440px;
}

.page-head {
  margin-bottom: 22px;
}

.page-head h1 {
  font-family: 'Fraunces', serif;
  font-weight: 700;
  font-size: 26px;
  letter-spacing: -0.01em;
}

.page-head p {
  margin-top: 6px;
  font-size: 13.5px;
  color: var(--muted);
  line-height: 1.5;
}

.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 18px;
  padding: 26px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--muted);
}

.input-wrap {
  position: relative;
  display: flex;
  align-items: center;
}

.input-wrap input {
  width: 100%;
  font-family: 'Inter', sans-serif;
  font-size: 14px;
  color: var(--ink);
  padding: 11px 40px 11px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  outline: none;
  transition: border-color .15s ease, background .15s ease;
}
.input-wrap input:focus { border-color: var(--amber); background: var(--panel); }
.input-wrap input.invalid { border-color: #C0504D; background: #FBEAEA; }
.input-wrap input::placeholder { color: #B7AF9F; }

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
  margin-top: 2px;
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

.rules {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.rules li {
  font-size: 12.5px;
  color: var(--muted);
  display: flex;
  align-items: center;
  gap: 8px;
}

.rules li.met {
  color: var(--sage);
}

.tick {
  width: 14px;
  text-align: center;
  font-weight: 700;
}

.submit-error {
  font-size: 13px;
  color: #B33A3A;
  background: #FBEAEA;
  border: 1px solid #E9C6C6;
  border-radius: 10px;
  padding: 10px 14px;
}

.submit-success {
  font-size: 13px;
  color: var(--sage);
  background: #E7EFE2;
  border: 1px solid #C8D9BE;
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
</style>