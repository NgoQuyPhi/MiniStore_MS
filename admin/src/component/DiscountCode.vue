<template>
  <section class="card">
    <div class="card-title">
      <span class="eyebrow">·</span>
      <h2>Mã giảm giá</h2>
    </div>

    <!-- Đã áp dụng mã thành công -->
    <div v-if="appliedCode" class="applied">
      <div class="applied-info">
        <span class="tag">{{ appliedCode }}</span>
        <span class="applied-text">Đã áp dụng — giảm {{ formatPrice(discountAmount) }}</span>
      </div>
      <button class="remove-btn" @click="removeCode">Hủy</button>
    </div>

    <!-- Form nhập mã -->
    <div v-else class="input-row">
      <input
        type="text"
        placeholder="Nhập mã giảm giá"
        v-model="inputCode"
        :disabled="checking"
        @keyup.enter="applyCode"
        @input="errorMsg = ''"
      />
      <button class="apply-btn" :disabled="!inputCode.trim() || checking" @click="applyCode">
        {{ checking ? 'Đang kiểm tra...' : 'Áp dụng' }}
      </button>
    </div>

    <p v-if="errorMsg" class="error-msg">{{ errorMsg }}</p>
  </section>
</template>

<script setup>
import { ref } from 'vue'

const props = defineProps({
  // Trong thực tế, thay hàm này bằng lời gọi API kiểm tra mã giảm giá thật ở backend
  validateCode: {
    type: Function,
    default: null
  },
  subtotal: {
    type: Number,
    default: 0
  }
})

const emit = defineEmits(['applied', 'removed'])

const inputCode = ref('')
const appliedCode = ref('')
const discountAmount = ref(0)
const checking = ref(false)
const errorMsg = ref('')



async function applyCode() {
  const code = inputCode.value.trim().toUpperCase()
  if (!code) return

  checking.value = true
  errorMsg.value = ''

  try {
    let result
    if (props.validateCode) {
      // Gọi hàm validate thật do component cha truyền vào (nên là API call)
      result = await props.validateCode(code, props.subtotal)
    } else {
      await new Promise(resolve => setTimeout(resolve, 500))
    }

    if (result.valid) {
      appliedCode.value = code
      discountAmount.value = Math.min(result.amount, props.subtotal)
      emit('applied', { code, amount: discountAmount.value })
    } else {
      errorMsg.value = result.message || 'Mã giảm giá không hợp lệ.'
    }
  } catch (e) {
    errorMsg.value = 'Không thể kiểm tra mã lúc này, vui lòng thử lại.'
  } finally {
    checking.value = false
  }
}

function removeCode() {
  appliedCode.value = ''
  discountAmount.value = 0
  inputCode.value = ''
  emit('removed')
}

function formatPrice(v) {
  return v.toLocaleString('vi-VN') + '₫'
}
</script>

<style scoped>
.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 24px;
}

.card-title {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 16px;
}

.eyebrow {
  font-family: 'IBM Plex Mono', monospace;
  font-size: 12px;
  color: var(--amber);
}

.card-title h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 18px;
  color: var(--ink);
}

.input-row {
  display: flex;
  gap: 10px;
}

.input-row input {
  flex: 1;
  font-family: 'Inter', sans-serif;
  font-size: 14px;
  color: var(--ink);
  padding: 11px 14px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  outline: none;
  text-transform: uppercase;
  transition: border-color .15s ease, background .15s ease;
}
.input-row input::placeholder { text-transform: none; color: #B7AF9F; }
.input-row input:focus { border-color: var(--amber); background: var(--panel); }
.input-row input:disabled { opacity: .6; }

.apply-btn {
  padding: 11px 18px;
  border: none;
  border-radius: 10px;
  background: var(--ink);
  color: var(--paper);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  transition: background .15s ease;
}
.apply-btn:hover:not(:disabled) { background: var(--amber); }
.apply-btn:disabled { background: var(--line); color: var(--muted); cursor: not-allowed; }

.error-msg {
  margin-top: 10px;
  font-size: 13px;
  color: #B33A3A;
}

.applied {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  background: var(--amber-soft);
  border: 1px solid var(--amber);
  border-radius: 10px;
}

.applied-info {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.tag {
  font-family: 'IBM Plex Mono', monospace;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--ink);
  background: var(--panel);
  padding: 3px 8px;
  border-radius: 6px;
  flex-shrink: 0;
}

.applied-text {
  font-size: 13.5px;
  color: var(--ink);
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.remove-btn {
  background: none;
  border: none;
  color: var(--muted);
  font-size: 13px;
  text-decoration: underline;
  text-underline-offset: 2px;
  cursor: pointer;
  flex-shrink: 0;
}
.remove-btn:hover { color: #B33A3A; }
</style>
