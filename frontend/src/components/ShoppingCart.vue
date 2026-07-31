<script setup>
import { ref,computed, onMounted,watch } from 'vue'
import { GetCart } from '../services/cartService'
import {  useRouter } from 'vue-router'

const isCartOpen = ref(false)
const route = useRouter()
const isAuth = ref(true)
const items = ref([])
const totalQty = computed(() => items.value.reduce((s, i) => s + i.so_luong, 0))
const subtotal = computed(() => items.value.reduce((s, i) => s + i.gia_ban * i.so_luong, 0))

const props = defineProps({
  SessionID:{type:String,default: ''},
  Products:{type:Array,required:true},
  UpdateItem: {type:Function, required:true},
  DeleteItem: {type:Function,required:true},
  popsuccess:{type:Function},
  poperror:{type:Function}
})

function close() {
  isCartOpen.value = false
}

function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms))
}

async function OpenCart() {

  if(!props.SessionID) {
    props.poperror("Bạn cần đăng nhập để xem giỏ hàng")

    await sleep(1500)
    route.push('/login')

  }
  else{
      isCartOpen.value = true
    const data = await GetCart(props.SessionID)

    if ( data.status === 'success' && data.cartData != null) {
      items.value = mergeProductsAndCart(props.Products, data.cartData)
    }
  }
}



function mergeProductsAndCart(products, cartData) {
  // Tạo Map để tra cứu nhanh số lượng và giá bán theo ma_sp
  const cartMap = new Map(
    cartData.map(item => [item.ma_sp, { so_luong: item.so_luong, gia_ban: item.gia_ban }])
  );

  // Lọc và merge dữ liệu
  return products
    .filter(p => cartMap.has(p.ma_sp))
    .map(p => ({
      ...p,
      ...cartMap.get(p.ma_sp)
    }));
}

function increase(ma_sp) {
  const session_id = localStorage.getItem('session_id')
  const product = items.value.find(p => p.ma_sp === ma_sp)
  if (product) {
    product.so_luong += 1
  }
  props.UpdateItem(ma_sp,1,session_id)

}
function decrease(ma_sp) {
  const session_id = localStorage.getItem('session_id')
  const product = items.value.find(p => p.ma_sp === ma_sp)
  if (product) {
    product.so_luong -= 1
  }
  if (product.so_luong == 0) {
    items.value = items.value.filter(p => p.ma_sp != product.ma_sp)
  }


  props.UpdateItem(ma_sp,-1,session_id)
}

function removeItem(ma_sp) {
    const session_id = localStorage.getItem('session_id')
  items.value = items.value.filter(p => p.ma_sp != ma_sp)

  props.DeleteItem(ma_sp,session_id)

}

function formatPrice(v) {
  return v.toLocaleString('vi-VN') + '₫'
}

</script>

<template>
  <div class="cart-root">
    <!-- Nút mở giỏ hàng (floating trigger) -->
    <button class="fab" @click="OpenCart" aria-label="Mở giỏ hàng">
      🛒
    </button>

    <!-- Overlay nền, click vào để đóng -->
    <Transition name="fade">
      <div v-if="isCartOpen" class="overlay" @click="close"></div>
    </Transition>

    <!-- Panel giỏ hàng trượt từ bên phải -->
    <Transition name="slide">
      <div class="cart" v-if="isCartOpen" role="dialog" aria-modal="true" aria-label="Giỏ hàng">
        <div class="cart-head">
          <h1>Giỏ hàng</h1>
          <div class="head-right">
            <span class="count"> {{totalQty}} sản phẩm</span>
            <button class="close-btn" @click="close" aria-label="Đóng giỏ hàng">✕</button>
          </div>
        </div>

        <!-- Vùng sản phẩm: tự cuộn khi danh sách tràn -->
        <div class="cart-list" v-if="items.length">
          <div class="item" v-for="item in items" :key="item.id">
            <div class="item-info">
              <div class="name">{{ item.ten_sp }}</div>

              <div class="item-row">
                <div class="qty">
                  <button @click="decrease(item.ma_sp)">−</button>
                  <span>{{ item.so_luong }}</span>
                  <button @click="increase(item.ma_sp)">+</button>
                </div>
                <div class="price"></div>
              </div>

              <div class="item-row">  
                <button class="remove" @click="removeItem(item.ma_sp)">Xóa</button>
              </div>
            </div>
          </div>
        </div>
        <div class="empty" v-else>
          <div class="icon">🛒</div>
          <div class="title">Giỏ hàng đang trống</div>
          <div>Hãy thêm sản phẩm bạn thích vào đây nhé.</div>
        </div>

        <div class="cart-summary">
          <div class="sum-row">
            <span>Tạm tính</span>
            <span>{{ formatPrice(subtotal) }}</span>
          </div>
          
        <RouterLink
            class="checkout-btn"
            :to="items.length ? '/checkout' : ''"
            :class="{ disabled: !items.length }"
        >
          {{ items.length ? 'Tiến hành thanh toán' : 'Giỏ hàng trống' }}
          </RouterLink> 
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.cart-root {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;
  font-family: 'Inter', sans-serif;
  z-index: 1001;
}

/* Nút nổi để mở giỏ hàng */
.fab {
  position: fixed;
  right: 24px;
  bottom: 24px;
  width: 56px;
  height: 56px;
  border-radius: 50%;
  border: none;
  background: var(--ink);
  color: var(--paper);
  font-size: 22px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 14px 30px -10px rgba(28, 27, 26, 0.45);
  z-index: 40;
  transition: transform .15s ease, background .15s ease;
}
.fab:hover { background: var(--amber); }
.fab:active { transform: scale(0.94); }

.badge {
  position: absolute;
  top: -4px;
  right: -4px;
  min-width: 20px;
  height: 20px;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--amber);
  color: #fff;
  font-size: 11px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  font-variant-numeric: tabular-nums;
  border: 2px solid var(--paper);
}

/* Lớp overlay phủ nền */
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(28, 27, 26, 0.5);
  backdrop-filter: blur(2px);
  z-index: 50;
}

/* Panel giỏ hàng dạng drawer, cố định bên phải màn hình */
.cart {
  position: fixed;
  top: 0;
  right: 0;
  height: 100%;
  width: 100%;
  max-width: 420px;
  background: var(--panel);
  color: var(--ink);
  box-shadow: -24px 0 60px -30px rgba(28, 27, 26, 0.5);
  display: flex;
  flex-direction: column;
  z-index: 1001;
}

.cart-head {
  padding: 22px 24px 16px;
  border-bottom: 1px solid var(--line);
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-shrink: 0;
}

.cart-head h1 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 22px;
  letter-spacing: -0.01em;
}

.head-right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.cart-head .count {
  font-size: 13px;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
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
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background .15s ease;
}
.close-btn:hover { background: var(--amber-soft); }

/* Vùng cuộn khi sản phẩm tràn */
.cart-list {
  flex: 1 1 auto;
  overflow-y: auto;
  padding: 8px 24px;
  min-height: 0;
}

.cart-list::-webkit-scrollbar { width: 6px; }
.cart-list::-webkit-scrollbar-track { background: transparent; }
.cart-list::-webkit-scrollbar-thumb { background: var(--line); border-radius: 10px; }
.cart-list::-webkit-scrollbar-thumb:hover { background: var(--muted); }
.cart-list { scrollbar-width: thin; scrollbar-color: var(--line) transparent; }

.item {
  display: flex;
  gap: 14px;
  padding: 16px 0;
  border-bottom: 1px solid var(--line);
}
.item:last-child { border-bottom: none; }

.thumb {
  width: 64px;
  height: 64px;
  border-radius: 12px;
  background: var(--amber-soft);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  flex-shrink: 0;
}

.item-info { flex: 1; min-width: 0; }

.item-info .name {
  font-weight: 600;
  font-size: 15px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.item-info .variant {
  font-size: 12.5px;
  color: var(--muted);
  margin-top: 2px;
}

.item-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
}

.qty {
  display: flex;
  align-items: center;
  border: 1px solid var(--line);
  border-radius: 999px;
  overflow: hidden;
}

.qty button {
  width: 26px;
  height: 26px;
  border: none;
  background: none;
  font-size: 15px;
  cursor: pointer;
  color: var(--ink);
}
.qty button:hover { background: var(--amber-soft); }

.qty span {
  min-width: 22px;
  text-align: center;
  font-size: 13px;
  font-variant-numeric: tabular-nums;
}

.price {
  font-weight: 600;
  font-size: 14.5px;
  font-variant-numeric: tabular-nums;
}

.remove {
  background: none;
  border: none;
  color: var(--muted);
  font-size: 12px;
  cursor: pointer;
  text-decoration: underline;
  text-underline-offset: 2px;
}
.remove:hover { color: #B33A3A; }

.empty {
  padding: 48px 24px;
  text-align: center;
  color: var(--muted);
}
.empty .icon { font-size: 32px; margin-bottom: 10px; }
.empty .title { font-family: 'Fraunces', serif; font-size: 17px; color: var(--ink); margin-bottom: 4px; }

.cart-summary {
  border-top: 1px solid var(--line);
  padding: 18px 24px 24px;
  background: var(--panel);
  flex-shrink: 0;

}

.sum-row {
  display: flex;
  justify-content: space-between;
  font-size: 14px;
  color: var(--muted);
  margin-bottom: 20px;
  
}

.sum-row.total {
  color: var(--ink);
  font-weight: 700;
  font-size: 17px;
  margin-top: 10px;
  margin-bottom: 16px;
}

.checkout-btn {
  width: 100%;
  padding: 14px;
  border: none;
  border-radius: 12px;
  background: var(--ink);
  color: var(--paper);
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: transform .15s ease, background .15s ease;
}
.checkout-btn:hover { background: var(--amber); }
.checkout-btn:active { transform: scale(0.98); }
.checkout-btn:disabled {
  background: var(--line);
  color: var(--muted);
  cursor: not-allowed;
}

.savings {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--sage);
  font-weight: 600;
}

/* Hiệu ứng chuyển động */
.fade-enter-active, .fade-leave-active { transition: opacity .25s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

.slide-enter-active, .slide-leave-active { transition: transform .3s ease; }
.slide-enter-from, .slide-leave-to { transform: translateX(100%); }

@media (prefers-reduced-motion: reduce) {
  .fade-enter-active, .fade-leave-active,
  .slide-enter-active, .slide-leave-active { transition: none; }
}
</style>
