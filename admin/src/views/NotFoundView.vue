<template>
  <div class="not-found">
    <div class="wrap">
      <div class="illustration">
        <span class="digit">4</span>
        <span class="basket">🛒</span>
        <span class="digit">4</span>
      </div>

      <h1>Không tìm thấy trang</h1>
      <p>Trang bạn đang tìm có thể đã bị xóa, đổi đường dẫn, hoặc chưa từng tồn tại.</p>

      <div class="actions">
        <button class="primary-btn" @click="goHome">Về trang chủ</button>
        <button class="secondary-btn" @click="goBack">← Quay lại trang trước</button>
      </div>

      <div class="suggestions" v-if="suggestions.length">
        <span class="suggestions-label">Có thể bạn đang tìm:</span>
        <div class="suggestion-links">
          <a
            v-for="s in suggestions"
            :key="s.to"
            href="#"
            class="suggestion-link"
            @click.prevent="$emit('navigate', s.to)"
          >
            {{ s.label }}
          </a>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  // Danh sách gợi ý điều hướng, tùy chỉnh theo nơi bạn đặt component (trang khách hàng/admin/thu ngân)
  suggestions: {
    type: Array,
    default: () => ([
      { label: 'Trang chủ', to: '/' },
      { label: 'Sản phẩm', to: '/products' },
      { label: 'Giỏ hàng', to: '/cart' },
      { label: 'Đơn hàng của tôi', to: '/orders' },
    ])
  }
})

const emit = defineEmits(['navigate'])

function goHome() {
  emit('navigate', '/')
}

function goBack() {
  // Dùng window.history trực tiếp để không phụ thuộc router — nếu bạn dùng Vue Router,
  // có thể thay bằng router.back() trong component cha khi bắt event, hoặc gọi thẳng ở đây nếu import useRouter
  window.history.back()
}
</script>

<style scoped>
.not-found {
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
  max-width: 460px;
  text-align: center;
}

.illustration {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-bottom: 8px;
}

.digit {
  font-family: 'Fraunces', serif;
  font-weight: 700;
  font-size: 92px;
  color: var(--amber-soft);
  line-height: 1;
}

.basket {
  font-size: 56px;
  transform: translateY(-6px);
}

h1 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 22px;
  margin-bottom: 8px;
}

p {
  font-size: 14px;
  color: var(--muted);
  line-height: 1.6;
  margin-bottom: 28px;
}

.actions {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 32px;
}

.primary-btn {
  padding: 13px;
  border: none;
  border-radius: 12px;
  background: var(--ink);
  color: var(--paper);
  font-size: 14.5px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease;
}
.primary-btn:hover { background: var(--amber); }

.secondary-btn {
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: none;
  color: var(--ink);
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease;
}
.secondary-btn:hover { background: var(--panel); border-color: var(--amber); }

.suggestions {
  border-top: 1px solid var(--line);
  padding-top: 20px;
}

.suggestions-label {
  font-size: 12.5px;
  color: var(--muted);
  display: block;
  margin-bottom: 10px;
}

.suggestion-links {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

.suggestion-link {
  font-size: 13px;
  color: var(--amber);
  background: var(--amber-soft);
  padding: 6px 14px;
  border-radius: 999px;
  text-decoration: none;
  font-weight: 600;
  transition: background .15s ease;
}
.suggestion-link:hover { background: #E5C4A0; }

@media (min-width: 480px) {
  .actions { flex-direction: row; }
  .primary-btn, .secondary-btn { flex: 1; }
}
</style>
