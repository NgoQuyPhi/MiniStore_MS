<template>
  <div class="create-order">
    <!-- Cột trái: chọn sản phẩm -->
    <div class="product-panel">
      <div class="search-wrap">
        <span class="search-icon">🔍</span>
        <input type="text" v-model="searchTerm" placeholder="Tìm sản phẩm theo tên..." />
      </div>

      <div class="category-tabs">
        <button
          v-for="c in categoryTabs"
          :key="c"
          class="cat-tab"
          :class="{ active: categoryFilter === c }"
          @click="categoryFilter = c"
        >
          {{ c || 'Tất cả' }}
        </button>
      </div>

      <div class="product-grid">
        <button
          v-for="p in filteredProducts"
          :key="p.id"
          class="product-card"
          :disabled="p.stock <= 0"
          @click="addToCart(p)"
        >
          <span class="p-emoji">{{ p.emoji || '📦' }}</span>
          <span class="p-name">{{ p.name }}</span>
          <span class="p-price">{{ formatPrice(p.price) }}</span>
          <span class="p-stock" :class="{ out: p.stock <= 0 }">
            {{ p.stock <= 0 ? 'Hết hàng' : `Còn ${p.stock}` }}
          </span>
        </button>
      </div>
    </div>

    <!-- Cột phải: giỏ hàng đang tạo -->
    <div class="cart-panel">
      <div class="cart-head">
        <h2>Đơn hàng mới</h2>
        <button class="clear-btn" v-if="cartItems.length" @click="clearCart">Xóa hết</button>
      </div>

      <div class="cart-list" v-if="cartItems.length">
        <div class="cart-item" v-for="item in cartItems" :key="item.id">
          <span class="ci-emoji">{{ item.emoji || '📦' }}</span>
          <div class="ci-info">
            <span class="ci-name">{{ item.name }}</span>
            <span class="ci-price">{{ formatPrice(item.price) }}</span>
          </div>
          <div class="qty">
            <button @click="decreaseQty(item)">−</button>
            <span>{{ item.qty }}</span>
            <button @click="increaseQty(item)" :disabled="item.qty >= item.stock">+</button>
          </div>
          <span class="ci-total">{{ formatPrice(item.price * item.qty) }}</span>
          <button class="remove-btn" @click="removeFromCart(item)">✕</button>
        </div>
      </div>

      <div v-else class="cart-empty">
        <div class="icon">🛒</div>
        <div>Chọn sản phẩm bên trái để thêm vào đơn hàng</div>
      </div>

      <!-- Thông tin khách hàng nhanh -->
      <div class="customer-quick">
        <input type="text" v-model.trim="customer.name" placeholder="Tên khách hàng (không bắt buộc)" />
        <input type="tel" v-model.trim="customer.phone" placeholder="Số điện thoại (không bắt buộc)" />
      </div>

      <!-- Phương thức thanh toán -->
      <div class="payment-quick">
        <button
          v-for="m in paymentMethods"
          :key="m.value"
          class="pay-option"
          :class="{ active: paymentMethod === m.value }"
          @click="paymentMethod = m.value"
        >
          {{ m.icon }} {{ m.label }}
        </button>
      </div>

      <!-- Tổng tiền -->
      <div class="cart-totals">
        <div class="row"><span>Tạm tính</span><span>{{ formatPrice(subtotal) }}</span></div>
        <div class="row total"><span>Tổng cộng</span><span>{{ formatPrice(subtotal) }}</span></div>
      </div>

      <p v-if="submitError" class="submit-error">{{ submitError }}</p>

      <button class="submit-btn" :disabled="!cartItems.length || submitting" @click="handleSubmit">
        {{ submitting ? 'Đang tạo đơn...' : `Tạo đơn hàng · ${formatPrice(subtotal)}` }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue'

const props = defineProps({
  products: {
    type: Array,
    default: () => ([
      { id: 1, name: 'Tai nghe không dây Aura', category: 'Âm thanh', price: 890000, stock: 32, emoji: '🎧' },
      { id: 2, name: 'Bàn phím cơ Compact 68', category: 'Phụ kiện máy tính', price: 1250000, stock: 4, emoji: '⌨️' },
      { id: 3, name: 'Chuột không dây Orbit', category: 'Phụ kiện máy tính', price: 450000, stock: 0, emoji: '🖱️' },
      { id: 4, name: 'Đèn bàn LED Studio', category: 'Đồ gia dụng', price: 620000, stock: 18, emoji: '💡' },
      { id: 5, name: 'Giá đỡ laptop nhôm', category: 'Phụ kiện máy tính', price: 380000, stock: 25, emoji: '💻' },
      { id: 6, name: 'Sạc nhanh 65W GaN', category: 'Phụ kiện máy tính', price: 520000, stock: 15, emoji: '🔌' },
    ])
  },
  // Hàm gọi API tạo đơn hàng thật, nên trả về Promise
  onCreateOrder: {
    type: Function,
    default: null
  }
})

const emit = defineEmits(['order-created'])

const searchTerm = ref('')
const categoryFilter = ref('')
const cartItems = ref([])
const customer = reactive({ name: '', phone: '' })
const paymentMethod = ref('cash')
const submitting = ref(false)
const submitError = ref('')

const paymentMethods = [
  { value: 'cash', icon: '💵', label: 'Tiền mặt' },
  { value: 'bank', icon: '🏦', label: 'Chuyển khoản' },
  { value: 'ewallet', icon: '📱', label: 'Ví điện tử' },
]

const categoryTabs = computed(() => ['', ...new Set(props.products.map(p => p.category).filter(Boolean))])

const filteredProducts = computed(() => {
  return props.products.filter(p => {
    const matchSearch = !searchTerm.value || p.name.toLowerCase().includes(searchTerm.value.toLowerCase())
    const matchCategory = !categoryFilter.value || p.category === categoryFilter.value
    return matchSearch && matchCategory
  })
})

const subtotal = computed(() => cartItems.value.reduce((s, i) => s + i.price * i.qty, 0))

function addToCart(product) {
  if (product.stock <= 0) return
  const existing = cartItems.value.find(i => i.id === product.id)
  if (existing) {
    if (existing.qty < existing.stock) existing.qty++
  } else {
    cartItems.value.push({ ...product, qty: 1 })
  }
}

function increaseQty(item) {
  if (item.qty < item.stock) item.qty++
}
function decreaseQty(item) {
  if (item.qty > 1) item.qty--
  else removeFromCart(item)
}
function removeFromCart(item) {
  cartItems.value = cartItems.value.filter(i => i.id !== item.id)
}
function clearCart() {
  cartItems.value = []
}

function formatPrice(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
}

async function handleSubmit() {
  submitError.value = ''

  const payload = {
    items: cartItems.value.map(i => ({ id: i.id, name: i.name, price: i.price, qty: i.qty })),
    customer: { ...customer },
    paymentMethod: paymentMethod.value,
    total: subtotal.value
  }

  if (!props.onCreateOrder) {
    emit('order-created', payload)
    resetForm()
    return
  }

  submitting.value = true
  try {
    const result = await props.onCreateOrder(payload)
    emit('order-created', result || payload)
    resetForm()
  } catch (e) {
    submitError.value = e?.message || 'Không thể tạo đơn hàng, vui lòng thử lại.'
  } finally {
    submitting.value = false
  }
}

function resetForm() {
  cartItems.value = []
  customer.name = ''
  customer.phone = ''
  paymentMethod.value = 'cash'
}
</script>

<style scoped>
.create-order {
  --ink: #1C1B1A; --paper: #F6F3EE; --panel: #FFFFFF;
  --amber: #C7702A; --amber-soft: #F0DCC9; --sage: #6B7F5B; --line: #E4DFD6; --muted: #8A8377;

  font-family: 'Inter', sans-serif;
  color: var(--ink);
  display: grid;
  grid-template-columns: 1.4fr 1fr;
  gap: 18px;
  height: 100%;
  align-items: start;
}

/* Cột sản phẩm */
.product-panel {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.search-wrap {
  position: relative;
}
.search-icon {
  position: absolute; left: 12px; top: 50%; transform: translateY(-50%);
  font-size: 13px; opacity: .6;
}
.search-wrap input {
  width: 100%;
  padding: 11px 12px 11px 34px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  font-size: 14px;
  outline: none;
}
.search-wrap input:focus { border-color: var(--amber); }

.category-tabs {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.cat-tab {
  padding: 7px 13px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--panel);
  color: var(--muted);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}
.cat-tab.active { background: var(--ink); color: var(--paper); border-color: var(--ink); }

.product-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
  overflow-y: auto;
  padding-right: 4px;
}

.product-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 16px 10px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--paper);
  cursor: pointer;
  transition: border-color .15s ease, transform .1s ease, background .15s ease;
  text-align: center;
}
.product-card:hover:not(:disabled) { border-color: var(--amber); background: var(--amber-soft); }
.product-card:active:not(:disabled) { transform: scale(0.97); }
.product-card:disabled { opacity: .5; cursor: not-allowed; }

.p-emoji { font-size: 26px; }
.p-name {
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.3;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.p-price { font-size: 13px; font-weight: 700; color: var(--amber); }
.p-stock { font-size: 11px; color: var(--muted); }
.p-stock.out { color: #B33A3A; }

/* Cột giỏ hàng */
.cart-panel {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  position: sticky;
  top: 0;
}

.cart-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.cart-head h2 { font-family: 'Fraunces', serif; font-weight: 600; font-size: 17px; }

.clear-btn {
  background: none; border: none; color: var(--muted);
  font-size: 12.5px; text-decoration: underline; cursor: pointer;
}
.clear-btn:hover { color: #B33A3A; }

.cart-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 280px;
  overflow-y: auto;
  padding-right: 2px;
}

.cart-item {
  display: flex;
  align-items: center;
  gap: 8px;
}
.ci-emoji { font-size: 16px; flex-shrink: 0; }
.ci-info { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.ci-name { font-size: 12.5px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ci-price { font-size: 11px; color: var(--muted); }

.qty {
  display: flex; align-items: center;
  border: 1px solid var(--line); border-radius: 999px; flex-shrink: 0;
}
.qty button { width: 22px; height: 22px; border: none; background: none; cursor: pointer; font-size: 13px; }
.qty button:hover:not(:disabled) { background: var(--amber-soft); }
.qty button:disabled { opacity: .4; cursor: not-allowed; }
.qty span { min-width: 18px; text-align: center; font-size: 12px; }

.ci-total { font-size: 12.5px; font-weight: 700; flex-shrink: 0; min-width: 70px; text-align: right; }

.remove-btn {
  background: none; border: none; color: var(--muted); cursor: pointer; font-size: 12px; flex-shrink: 0;
}
.remove-btn:hover { color: #B33A3A; }

.cart-empty {
  text-align: center;
  padding: 30px 10px;
  color: var(--muted);
  font-size: 13px;
}
.cart-empty .icon { font-size: 26px; margin-bottom: 8px; }

.customer-quick {
  display: flex;
  flex-direction: column;
  gap: 8px;
  border-top: 1px solid var(--line);
  padding-top: 14px;
}
.customer-quick input {
  padding: 9px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  font-size: 13px;
  outline: none;
}
.customer-quick input:focus { border-color: var(--amber); }

.payment-quick {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 6px;
}
.pay-option {
  padding: 9px 6px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}
.pay-option.active { background: var(--amber-soft); border-color: var(--amber); color: var(--ink); }

.cart-totals {
  border-top: 1px solid var(--line);
  padding-top: 12px;
}
.row { display: flex; justify-content: space-between; font-size: 13px; color: var(--muted); }
.row.total { font-size: 17px; font-weight: 700; color: var(--ink); margin-top: 4px; }

.submit-error {
  font-size: 12.5px; color: #B33A3A; background: #FBEAEA;
  border: 1px solid #E9C6C6; border-radius: 10px; padding: 9px 12px;
}

.submit-btn {
  padding: 14px;
  border: none;
  border-radius: 12px;
  background: var(--ink);
  color: var(--paper);
  font-size: 14.5px;
  font-weight: 700;
  cursor: pointer;
  transition: background .15s ease;
}
.submit-btn:hover:not(:disabled) { background: var(--amber); }
.submit-btn:disabled { background: var(--line); color: var(--muted); cursor: not-allowed; }

@media (max-width: 900px) {
  .create-order { grid-template-columns: 1fr; }
  .cart-panel { position: static; }
}
</style>
