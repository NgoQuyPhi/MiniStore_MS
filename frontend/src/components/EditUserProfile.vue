<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="modelValue" class="overlay" @click.self="handleCancel">
        <div class="modal" role="dialog" aria-modal="true" aria-label="Chỉnh sửa thông tin người dùng">
          <div class="modal-head">
            <h2>Chỉnh sửa thông tin</h2>
            <button class="close-btn" @click="handleCancel" aria-label="Đóng">✕</button>
          </div>

          <form class="modal-body" @submit.prevent="handleSubmit">
            <div class="avatar-row">
              <div class="avatar">{{ initials }}</div>
              <div class="avatar-hint">
                <span class="hint-title">Ảnh đại diện</span>
                <span class="hint-desc">Dùng chữ viết tắt tên khi chưa có ảnh</span>
              </div>
            </div>

            <div class="field-grid">
              <label class="field field-full">
                <span>Họ và tên <em>*</em></span>
                <input
                  type="text"
                  v-model.trim="form.fullName"
                  placeholder="Nguyễn Văn A"
                  :class="{ invalid: errors.fullName }"
                  @input="errors.fullName = ''"
                />
                <span v-if="errors.fullName" class="field-error">{{ errors.fullName }}</span>
              </label>

              <label class="field">
                <span>Số điện thoại <em>*</em></span>
                <input
                  type="tel"
                  v-model.trim="form.phone"
                  placeholder="09xx xxx xxx"
                  :class="{ invalid: errors.phone }"
                  @input="errors.phone = ''"
                />
                <span v-if="errors.phone" class="field-error">{{ errors.phone }}</span>
              </label>

              <label class="field">
                <span>Email <em>*</em></span>
                <input
                  type="email"
                  v-model.trim="form.email"
                  placeholder="ban@email.com"
                  :class="{ invalid: errors.email }"
                  @input="errors.email = ''"
                />
                <span v-if="errors.email" class="field-error">{{ errors.email }}</span>
              </label>
            </div>

            <p v-if="submitError" class="submit-error">{{ submitError }}</p>

            <div class="modal-actions">
              <button type="button" class="cancel-btn" @click="handleCancel" :disabled="saving">
                Hủy
              </button>
              <button type="submit" class="save-btn" :disabled="saving">
                {{ saving ? 'Đang lưu...' : 'Lưu thay đổi' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, reactive, watch, computed } from 'vue'

const props = defineProps({
  // modelValue = null/false khi đóng, = object user khi mở modal (đóng vai trò v-model điều khiển hiển thị)
  modelValue: {
    type: [Object, Boolean, null],
    default: null
  },
  // Hàm gọi API lưu thông tin, do component cha truyền vào (nên trả về Promise)
    OnSave: {
    type: Function,
    required: true
  },
  UserData: {
    type: Object,
    required: true
  }
})


const emit = defineEmits(['update:modelValue', 'saved', 'cancel'])

const form = reactive({
  fullName: props.UserData.ho_ten,
  phone: props.UserData.so_dien_thoai,
  email: props.UserData.email
})

const errors = reactive({
  fullName: '',
  phone: '',
  email: ''
})

const saving = ref(false)
const submitError = ref('')

// Mỗi khi modal mở với dữ liệu user mới, đổ dữ liệu vào form
watch(() => props.modelValue, (user) => {
  if (user && typeof user === 'object') {
    form.fullName = user.fullName || ''
    form.phone = user.phone || ''
    form.email = user.email || ''
    submitError.value = ''
  }
}, { immediate: true })

const initials = computed(() => {
  const name = form.fullName.trim()
  if (!name) return '?'
  const parts = name.split(' ').filter(Boolean)
  const first = parts[0]?.[0] || ''
  const last = parts.length > 1 ? parts[parts.length - 1][0] : ''
  return (first + last).toUpperCase()
})

function validate() {
  let valid = true

  if (!form.fullName.trim()) {
    errors.fullName = 'Vui lòng nhập họ tên.'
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

  if (!form.email.trim()) {
    errors.email = 'Vui lòng nhập email.'
    valid = false
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email.trim())) {
    errors.email = 'Email không hợp lệ.'
    valid = false
  }

  return valid
}

async function handleSubmit() {
  submitError.value = ''
  if (!validate()) return

  const payload = { ...form }

  props.OnSave(payload)
}

function handleCancel() {
  if (saving.value) return
  emit('cancel')
  emit('update:modelValue', null)
}
</script>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(28, 27, 26, 0.55);
  backdrop-filter: blur(2px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  z-index: 2000;
}

.modal {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;

  font-family: 'Inter', sans-serif;
  background: var(--panel);
  border-radius: 20px;
  width: 100%;
  max-width: 460px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 30px 70px -20px rgba(28, 27, 26, 0.4);
}

.modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 22px 24px;
  border-bottom: 1px solid var(--line);
  position: sticky;
  top: 0;
  background: var(--panel);
}

.modal-head h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 19px;
  color: var(--ink);
}

.close-btn {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  border: 1px solid var(--line);
  background: none;
  cursor: pointer;
  font-size: 13px;
  color: var(--ink);
}
.close-btn:hover { background: var(--amber-soft); }

.modal-body {
  padding: 22px 24px 24px;
}

.avatar-row {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 22px;
}

.avatar {
  width: 52px;
  height: 52px;
  border-radius: 50%;
  background: var(--amber-soft);
  color: var(--amber);
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 18px;
  flex-shrink: 0;
}

.avatar-hint {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.hint-title {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--ink);
}

.hint-desc {
  font-size: 12px;
  color: var(--muted);
}

.field-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.field-full { grid-column: 1 / -1; }

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--muted);
}

.field em {
  color: var(--amber);
  font-style: normal;
}

.field input {
  font-family: 'Inter', sans-serif;
  font-size: 14px;
  color: var(--ink);
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  outline: none;
  transition: border-color .15s ease, background .15s ease;
}
.field input:focus { border-color: var(--amber); background: var(--panel); }
.field input.invalid { border-color: #C0504D; background: #FBEAEA; }
.field input::placeholder { color: #B7AF9F; }

.field-error {
  font-size: 12px;
  color: #B33A3A;
}

.submit-error {
  margin-top: 4px;
  margin-bottom: 4px;
  font-size: 13px;
  color: #B33A3A;
  background: #FBEAEA;
  border: 1px solid #E9C6C6;
  border-radius: 10px;
  padding: 10px 14px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 22px;
}

.cancel-btn {
  padding: 11px 18px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: none;
  color: var(--ink);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease;
}
.cancel-btn:hover:not(:disabled) { background: var(--paper); }
.cancel-btn:disabled { opacity: .6; cursor: not-allowed; }

.save-btn {
  padding: 11px 20px;
  border: none;
  border-radius: 10px;
  background: var(--ink);
  color: var(--paper);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease;
}
.save-btn:hover:not(:disabled) { background: var(--amber); }
.save-btn:disabled { background: var(--line); color: var(--muted); cursor: not-allowed; }

.fade-enter-active, .fade-leave-active { transition: opacity .2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

@media (max-width: 480px) {
  .field-grid { grid-template-columns: 1fr; }
}

@media (prefers-reduced-motion: reduce) {
  .fade-enter-active, .fade-leave-active { transition: none; }
}
</style>
