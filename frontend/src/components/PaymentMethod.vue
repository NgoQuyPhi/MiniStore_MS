<template>
  <section class="card">
    <div class="card-title">
      <span class="eyebrow">02</span>
      <h2>Phương thức thanh toán</h2>
    </div>

    <div class="options">
      <label
        v-for="method in methods"
        :key="method.value"
        class="option"
        :class="{ active: modelValue === method.value }"
      >
        <input
          type="radio"
          name="payment-method"
          :value="method.value"
          :checked="modelValue === method.value"
          @change="emit('update:modelValue', method.value)"
        />
        <span class="icon">{{ method.icon }}</span>
        <span class="text">
          <span class="label">{{ method.label }}</span>
          <span class="desc">{{ method.desc }}</span>
        </span>
        <span class="dot"></span>
      </label>
    </div>

    <!-- Gợi ý xem lại QR nếu khách đã chọn chuyển khoản nhưng đóng popup trước đó -->
    <button
      v-if="modelValue === 'bank'"
      class="show-qr-link"
      @click="showQrPopup = true"
    >
      Xem lại mã QR chuyển khoản
    </button>
  </section>

  <!-- Teleport ra <body> để tránh bị header/section khác che do z-index/stacking context -->
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="showQrPopup" class="qr-overlay" @click.self="showQrPopup = false">
        <div class="qr-modal" role="dialog" aria-modal="true" aria-label="Mã QR chuyển khoản">
          <button class="qr-close" @click="showQrPopup = false" aria-label="Đóng">✕</button>

          <h3>Quét mã để chuyển khoản</h3>
          <p class="qr-sub">Sử dụng app ngân hàng hoặc ví điện tử để quét mã bên dưới</p>

          <img :src="qrImage" alt="Mã QR chuyển khoản" class="qr-image" />

          <div class="bank-info" v-if="bankInfo">
            <div class="bank-row">
              <span>Ngân hàng</span>
              <strong>{{ bankInfo.bankName }}</strong>
            </div>
            <div class="bank-row">
              <span>Số tài khoản</span>
              <strong class="mono">{{ bankInfo.accountNumber }}</strong>
            </div>
            <div class="bank-row">
              <span>Chủ tài khoản</span>
              <strong>{{ bankInfo.accountName }}</strong>
            </div>
            <div class="bank-row" v-if="bankInfo.amount">
              <span>Số tiền</span>
              <strong class="mono">{{ formatPrice(bankInfo.amount) }}</strong>
            </div>
          </div>

          <p class="qr-note">Đơn hàng sẽ được xác nhận tự động sau khi chúng tôi nhận được thanh toán.</p>

          <button class="qr-done-btn" @click="showQrPopup = false">Tôi đã chuyển khoản</button>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  modelValue: {
    type: String,
    default: 'TienMat'
  },
  // Ảnh QR do backend sinh ra (thường kèm số tiền + nội dung chuyển khoản đã mã hoá sẵn)
  qrImage: {
    type: String,
    default: 'https://img.vietqr.io/image/970436-0123456789-compact2.png'
  },
  bankInfo: {
    type: Object,
    default: () => null
    // Cấu trúc: { bankName, accountNumber, accountName, amount }
  }
})

const emit = defineEmits(['update:modelValue'])

const methods = [
  { value: 'TienMat', icon: '💵', label: 'Thanh toán khi nhận hàng', desc: 'Trả tiền mặt cho người giao hàng' },
  { value: 'ChuyenKhoan', icon: '🏦', label: 'Chuyển khoản ngân hàng', desc: 'Nhận mã QR sau khi đặt hàng' },
]

const showQrPopup = ref(false)

// Tự động mở popup QR ngay khi khách chọn phương thức "bank"
watch(() => props.modelValue, (newVal, oldVal) => {
  if (newVal === 'ChuyenKhoan' && newVal !== oldVal) {
    showQrPopup.value = true
  }
})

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
  margin-bottom: 18px;
}

.eyebrow {
  font-family: 'IBM Plex Mono', monospace;
  font-size: 12px;
  color: var(--amber);
  letter-spacing: 0.05em;
}

.card-title h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 18px;
  color: var(--ink);
}

.options {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.option {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 12px;
  cursor: pointer;
  transition: border-color .15s ease, background .15s ease;
}

.option:hover {
  border-color: var(--amber);
}

.option.active {
  border-color: var(--amber);
  background: var(--amber-soft);
}

.option input {
  position: absolute;
  opacity: 0;
  pointer-events: none;
}

.icon {
  font-size: 20px;
  flex-shrink: 0;
}

.text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex: 1;
}

.label {
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
}

.desc {
  font-size: 12.5px;
  color: var(--muted);
}

.dot {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  border: 1.5px solid var(--line);
  flex-shrink: 0;
  position: relative;
}

.option.active .dot {
  border-color: var(--amber);
}

.option.active .dot::after {
  content: '';
  position: absolute;
  inset: 3px;
  border-radius: 50%;
  background: var(--amber);
}

.show-qr-link {
  margin-top: 12px;
  background: none;
  border: none;
  color: var(--amber);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  text-decoration: underline;
  text-underline-offset: 2px;
  padding: 0;
}

/* Overlay + modal QR — teleport ra body nên style không phụ thuộc vào .card cha */
.qr-overlay {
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

.qr-modal {
  position: relative;
  background: var(--panel);
  border-radius: 20px;
  padding: 28px;
  width: 100%;
  max-width: 360px;
  text-align: center;
  box-shadow: 0 30px 70px -20px rgba(28, 27, 26, 0.4);
}

.qr-close {
  position: absolute;
  top: 14px;
  right: 14px;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  border: 1px solid var(--line);
  background: none;
  cursor: pointer;
  font-size: 13px;
  color: var(--ink);
}
.qr-close:hover { background: var(--amber-soft); }

.qr-modal h3 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 18px;
  color: var(--ink);
  margin-bottom: 6px;
}

.qr-sub {
  font-size: 13px;
  color: var(--muted);
  margin-bottom: 18px;
}

.qr-image {
  width: 200px;
  height: 200px;
  object-fit: contain;
  border: 1px solid var(--line);
  border-radius: 14px;
  padding: 10px;
  margin: 0 auto 18px;
  display: block;
  background: #fff;
}

.bank-info {
  background: var(--paper);
  border-radius: 12px;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 14px;
  text-align: left;
}

.bank-row {
  display: flex;
  justify-content: space-between;
  font-size: 13.5px;
  color: var(--muted);
  gap: 12px;
}

.bank-row strong {
  color: var(--ink);
  font-weight: 600;
  text-align: right;
}

.bank-row strong.mono {
  font-family: 'IBM Plex Mono', monospace;
}

.qr-note {
  font-size: 12px;
  color: var(--muted);
  line-height: 1.4;
  margin-bottom: 18px;
}

.qr-done-btn {
  width: 100%;
  padding: 13px;
  border: none;
  border-radius: 12px;
  background: var(--ink);
  color: var(--paper);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease;
}
.qr-done-btn:hover { background: var(--amber); }

.fade-enter-active, .fade-leave-active { transition: opacity .2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

@media (prefers-reduced-motion: reduce) {
  .fade-enter-active, .fade-leave-active { transition: none; }
}
</style>
