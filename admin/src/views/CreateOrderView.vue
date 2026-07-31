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
          @click="addToCart(p)"
        >
          <span class="p-emoji">{{ p.emoji || '📦' }}</span>
          <span class="p-ten_sp">{{ p.ten_sp }}</span>
          <span class="p-gia_ban">{{ formatgia_ban(p.gia_ban) }}</span>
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
            <span class="ci-ten_sp">{{ item.ten_sp }}</span>
            <span class="ci-gia_ban">{{ formatgia_ban(item.gia_ban) }}</span>
          </div>
          <div class="so_luong">
            <button @click="decreaseso_luong(item)">−</button>
            <span>{{ item.so_luong }}</span>
            <button @click="increaseso_luong(item)">+</button>
          </div>
          <span class="ci-total">{{ formatgia_ban(item.gia_ban * item.so_luong) }}</span>
          <button class="remove-btn" @click="removeFromCart(item)">✕</button>
        </div>
      </div>

      <div v-else class="cart-empty">
        <div class="icon">🛒</div>
        <div>Chọn sản phẩm bên trái để thêm vào đơn hàng</div>
      </div>

      <!-- Mã giảm giá -->
      <div class="discount-section" v-if="cartItems.length">
        <div v-if="appliedDiscount" class="discount-applied">
          <span class="tag">{{ appliedDiscount.code }}</span>
          <span class="applied-text" v-if="appliedDiscount">Giảm {{ formatgia_ban(discountInOrder) }}</span>

          <button class="remove-discount-btn" @click="removeDiscount">Hủy</button>
        </div>
        <div v-else class="discount-input-row">
          <input
            type="text"
            v-model="discountInput"
            placeholder="Nhập mã giảm giá"
            :disabled="checkingDiscount"
            @keyup.enter="applyDiscount"
            @input="discountError = ''"
          />
          <button class="apply-discount-btn" :disabled="!discountInput.trim() || checkingDiscount" @click="applyDiscount">
            {{ checkingDiscount ? '...' : 'Áp dụng' }}
          </button>
        </div>
        <p v-if="discountError" class="discount-error">{{ discountError }}</p>
      </div>

      <!-- Thông tin khách hàng nhanh -->
      <div class="customer-quick">
        <input type="text" v-model.trim="customer.ten_khach_hang" placeholder="Tên khách hàng (không bắt buộc)" />
        <input type="tel" v-model.trim="customer.so_dien_thoai" placeholder="Số điện thoại (không bắt buộc)" />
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
        <div class="row"><span>Tạm tính</span><span>{{ formatgia_ban(subtotal) }}</span></div>
        <div class="row" v-if="appliedDiscount"><span>Giảm giá</span><span class="discount-amount">−{{ formatgia_ban(discountInOrder) }}</span></div>
        <div class="row total"><span>Tổng cộng</span><span>{{ formatgia_ban(finalTotal) }}</span></div>
      </div>

      <p v-if="submitError" class="submit-error">{{ submitError }}</p>

      <button class="submit-btn" :disabled="!cartItems.length || submitting" @click="handleSubmit">
        {{ submitting ? 'Đang tạo đơn...' : `Tạo đơn hàng · ${formatgia_ban(finalTotal)}` }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { GetAllProduct,GetDiscount,CreateOrder } from '../services/adminService'

const props = defineProps({
  NoticeError:{type:Function,required:true},
  NoticeSuccess:{type:Function,required:true},
})

const productsData = ref([])

const emit = defineEmits(['order-created'])

const searchTerm = ref('')
const categoryFilter = ref('')
const cartItems = ref([])
const customer = reactive({ ten_khach_hang: '', so_dien_thoai: '' })
const paymentMethod = ref('TienMat')
const submitting = ref(false)
const submitError = ref('')

const discountInput = ref('')
const appliedDiscount = ref(null) // { code, amount }
const checkingDiscount = ref(false)
const discountError = ref('')


const paymentMethods = [
  { value: 'TienMat', icon: '💵', label: 'Tiền mặt' },
  { value: 'ChuyenKhoan', icon: '🏦', label: 'Chuyển khoản' },

]

const categoryTabs = computed(() => ['', ...new Set(productsData.value.map(p => p.ten_danh_muc).filter(Boolean))])

const filteredProducts = computed(() => {
  return productsData.value.filter(p => {
    const matchSearch = !searchTerm.value || p.ten_sp.toLowerCase().includes(searchTerm.value.toLowerCase())
    const matchCategory = !categoryFilter.value || p.ten_danh_muc === categoryFilter.value
    return matchSearch && matchCategory
  })
})

const subtotal = computed(() => cartItems.value.reduce((s, i) => s + i.gia_ban * i.so_luong, 0))

const discountInOrder = computed(() => {
  if(!appliedDiscount.value) return 0
  if (appliedDiscount.value.loai === 'truc_tiep') {
    return appliedDiscount.value.gia_tri
  } else {
    return subtotal.value*appliedDiscount.value.gia_tri/100
  }
})

const finalTotal = computed(() => {
  return subtotal.value - discountInOrder.value
})

onMounted(async () => {
  const ProductData = await GetAllProduct()

  productsData.value = ProductData.product
})

// Giới hạn discount không vượt quá tạm tính, phòng trường hợp bớt sản phẩm sau khi đã áp mã


watch(cartItems, (items) => {
  if (!items.length) removeDiscount()
}, { deep: true })

function addToCart(product) {
  if (product.stock <= 0) return
  const existing = cartItems.value.find(i => i.id === product.id)
  if (existing) {
    if (existing.so_luong < existing.stock) existing.so_luong++
  } else {
    cartItems.value.push({ ...product, so_luong: 1 })
  }
}

function increaseso_luong(item) {
  item.so_luong++
}
function decreaseso_luong(item) {
  if (item.so_luong > 1) item.so_luong--
  else removeFromCart(item)
}
function removeFromCart(item) {
  cartItems.value = cartItems.value.filter(i => i.id !== item.id)
}
function clearCart() {
  cartItems.value = []
}

function formatgia_ban(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
}

async function applyDiscount() {
  const code = discountInput.value.trim().toUpperCase()
  if (!code) return

  checkingDiscount.value = true
  
  const discount = await GetDiscount(code)

  if(discount.status === 'success') {
    appliedDiscount.value = discount.giam_gia
  } else {
    discountError.value = discount.error
    checkingDiscount.value = false
  }
}

function removeDiscount() {
  appliedDiscount.value = null
  discountInput.value = ''
  discountError.value = ''
  checkingDiscount.value = false
}

async function handleSubmit() {
  submitError.value = ''
  submitting.value = true

  const payload = {
    chi_tiet: cartItems.value.map(i => ({ ma_sp: i.ma_sp, gia_ban: i.gia_ban, so_luong: i.so_luong })),
    ho_ten: customer.ten_khach_hang,
    tong_tien : subtotal.value,
    so_dien_thoai: customer.so_dien_thoai,
    phuong_thuc_thanh_toan: paymentMethod.value,
    ma_giam_gia: discountInput.value.trim().toUpperCase(),
  }

  const createRes = await CreateOrder(payload)

  if(createRes.status === 'success') {
    props.NoticeSuccess(createRes.message)
    resetForm()
    submitting.value = false
  } else {
    submitting.value = false

    props.NoticeError(createRes.error)
  }

  
}

function resetForm() {
  cartItems.value = []
  customer.ten_sp = ''
  customer.phone = ''
  paymentMethod.value = 'cash'
  removeDiscount()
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
.p-ten_sp {
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.3;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.p-gia_ban { font-size: 13px; font-weight: 700; color: var(--amber); }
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
.ci-ten_sp { font-size: 12.5px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ci-gia_ban { font-size: 11px; color: var(--muted); }

.so_luong {
  display: flex; align-items: center;
  border: 1px solid var(--line); border-radius: 999px; flex-shrink: 0;
}
.so_luong button { width: 22px; height: 22px; border: none; background: none; cursor: pointer; font-size: 13px; }
.so_luong button:hover:not(:disabled) { background: var(--amber-soft); }
.so_luong button:disabled { opacity: .4; cursor: not-allowed; }
.so_luong span { min-width: 18px; text-align: center; font-size: 12px; }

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

.discount-section {
  border-top: 1px solid var(--line);
  padding-top: 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.discount-input-row {
  display: flex;
  gap: 8px;
}
.discount-input-row input {
  flex: 1;
  padding: 9px 11px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  font-size: 13px;
  outline: none;
  text-transform: uppercase;
}
.discount-input-row input::placeholder { text-transform: none; color: #B7AF9F; }
.discount-input-row input:focus { border-color: var(--amber); }

.apply-discount-btn {
  padding: 9px 14px;
  border: none;
  border-radius: 10px;
  background: var(--ink);
  color: var(--paper);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}
.apply-discount-btn:hover:not(:disabled) { background: var(--amber); }
.apply-discount-btn:disabled { background: var(--line); color: var(--muted); cursor: not-allowed; }

.discount-applied {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 12px;
  background: var(--amber-soft);
  border: 1px solid var(--amber);
  border-radius: 10px;
}
.discount-applied .tag {
  font-family: 'IBM Plex Mono', monospace;
  font-size: 11.5px;
  font-weight: 700;
  background: var(--panel);
  padding: 2px 7px;
  border-radius: 6px;
  flex-shrink: 0;
}
.applied-text {
  font-size: 12.5px;
  font-weight: 500;
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.remove-discount-btn {
  background: none;
  border: none;
  color: var(--muted);
  font-size: 12px;
  text-decoration: underline;
  cursor: pointer;
  flex-shrink: 0;
}
.remove-discount-btn:hover { color: #B33A3A; }

.discount-error {
  font-size: 12px;
  color: #B33A3A;
}

.discount-amount { color: var(--sage); }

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