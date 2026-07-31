<template>
  <div class="detail-view">
    <div class="wrap">

      <template v-if="order">
        <header class="page-head">
          <button class="back-btn" @click="$emit('back')">← Quay lại</button>
          <div class="head-row">
            <div>
              <h1>Đơn hàng #{{ order.ma_don }}</h1>
              <span class="order-date">Đặt ngày {{ formatDate(order.ngay_dat_don) }}</span>
            </div>
            <span class="status" :class="statusClass(order.trang_thai)">{{ statusLabel(order.trang_thai) }}</span>
          </div>
        </header>

        <!-- Timeline trạng thái -->
        <div class="timeline card">
          <div
            v-for="(step, i) in timelineSteps"
            :key="step.key"
            class="tl-step"
            :class="{ done: i <= currentStepIndex, current: i === currentStepIndex, cancelled: order.status === 'cancelled' }"
          >
            <div class="tl-dot"></div>
            <div class="tl-text">
              <span class="tl-label">{{ step.label }}</span>
              <span class="tl-time" v-if="step.time">{{ formatDate(step.time) }}</span>
            </div>
          </div>
        </div>

        <!-- Khối nổi bật: hủy đơn, chỉ hiện khi đang chờ xác nhận -->
        <div v-if="order.trang_thai === 'ChoXacNhan'" class="cancel-banner">
          <div class="cancel-text">
            <span class="cancel-icon">⏳</span>
            <div>
              <div class="cancel-title">Đơn hàng đang chờ xác nhận</div>
              <div class="cancel-desc">Bạn có thể hủy đơn miễn phí trong lúc đơn chưa được xác nhận.</div>
            </div>
          </div>
          <button class="cancel-btn" @click="showConfirm = true" :disabled="cancelling">
            {{ cancelling ? 'Đang hủy...' : 'Hủy đơn hàng' }}
          </button>
        </div>

        <div v-else-if="order.status === 'cancelled'" class="cancelled-banner">
          <span class="icon">✕</span>
          Đơn hàng này đã được hủy{{ order.cancelledAt ? ' vào ' + formatDate(order.cancelledAt) : '' }}.
        </div>

        <p v-if="cancelError" class="cancel-error">{{ cancelError }}</p>

        <!-- Sản phẩm -->
        <section class="card">
          <h2 class="card-title">Sản phẩm</h2>
          <div class="items">
            <div class="item" v-for="item in orderDetail" :key="item.id">
              <span class="item-emoji">{{ item.emoji || '📦' }}</span>
              <div class="item-info">
                <span class="item-name">{{ item.ten_sp }}</span>
                <span class="item-qty">Số lượng: {{ item.so_luong }}</span>
              </div>
              <span class="item-price">{{ formatPrice(item.gia_ban * item.so_luong) }}</span>
            </div>
          </div>

          <div class="totals">
            <div class="row"><span>Tạm tính</span><span>{{ formatPrice(subtotal) }}</span></div>
            <div class="row"><span>Phí vận chuyển</span><span>{{ subtotal === 0 || subtotal >= 1000000 ? 'Miễn phí' : formatPrice(30000) }}</span></div>
            <div class="row" v-if="order.chiet_khau"><span>Giảm giá</span><span class="discount">−{{ formatPrice(order.chiet_khau) }}</span></div>
            <div class="row total"><span>Tổng cộng</span><span>{{ formatPrice(subtotal - order.chiet_khau + order.phi_van_chuyen) }}</span></div>
          </div>
        </section>

        <!-- Thông tin giao hàng & thanh toán -->
        <div class="two-col">
          <section class="card">
            <h2 class="card-title">Thông tin giao hàng</h2>
            <dl class="info-list">
              <div class="info-row"><dt>Người nhận</dt><dd>{{ props.user_data.ho_ten }}</dd></div>
              <div class="info-row"><dt>Số điện thoại</dt><dd>{{ props.user_data.so_dien_thoai }}</dd></div>
              <div class="info-row"><dt>Địa chỉ</dt><dd>{{ DiaChi.dia_chi }}</dd></div>
              <div class="info-row" v-if="DiaChi.ghi_chu"><dt>Ghi chú</dt><dd>{{ DiaChi.ghi_chu }}</dd></div>
            </dl>
          </section>

          <section class="card">
            <h2 class="card-title">Thanh toán</h2>
            <dl class="info-list">
              <div class="info-row"><dt>Phương thức</dt><dd>{{ paymentLabel(order.phuong_thuc_thanh_toan) }}</dd></div>
            </dl>
          </section>
        </div>
      </template>

      <!-- Không tìm thấy đơn -->
      <div v-else class="empty">
        <div class="icon">🔍</div>
        <div class="title">Không tìm thấy đơn hàng</div>
        <RouterLink to ="/profile" class="back-btn">← Quay lại danh sách</RouterLink>
      </div>
    </div>

    <!-- Modal xác nhận hủy đơn -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showConfirm" class="overlay" @click.self="showConfirm = false">
          <div class="confirm-modal" role="dialog" aria-modal="true">
            <div class="confirm-icon">⚠️</div>
            <h3>Hủy đơn hàng này?</h3>
            <p>Hành động này không thể hoàn tác. Đơn hàng #{{ order?.code }} sẽ bị hủy vĩnh viễn.</p>
            <div class="confirm-actions">
              <button class="keep-btn" @click="showConfirm = false" :disabled="cancelling">Giữ đơn hàng</button>
              <button class="confirm-cancel-btn" @click="confirmCancel" :disabled="cancelling">
                {{ cancelling ? 'Đang hủy...' : 'Đồng ý hủy đơn' }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { GetOrderByOrder } from '../services/orderService'
// Cấu trúc order mong đợi từ backend:
// { id, code, createdAt, status: 'pending'|'confirmed'|'shipping'|'delivered'|'cancelled',
//   cancelledAt, items: [{id,name,price,qty,emoji}], subtotal, shippingFee, discount, total,
//   recipientName, recipientPhone, address, note, paymentMethod, isPaid,
//   timeline: { pending: date, confirmed: date, shipping: date, delivered: date } }
const props = defineProps({
  products:{type:Array,required:true},
  user_data:{type:Object},
  popsuccess:{type:Function},
  poperror:{type:Function},
})

const route = useRoute()
const ma_don = route.params.id  // lấy param từ query
const showConfirm = ref(false)
const cancelling = ref(false)
const cancelError = ref('')
const order = ref({})
const orderDetail = ref([])
const DiaChi = ref({})

onMounted(async () => {

  const data = await GetOrderByOrder(ma_don)

  if(data.status === 'success') {
    order.value = data.order
    orderDetail.value = mergeProductsAndCart(props.products,data.chi_tiet)
    DiaChi.value = data.dia_chi
  }  
})

const STATUS_MAP = {
  ChoXacNhan: { label: 'Chờ xác nhận', cls: 'pending' },
  DaXacNhan: { label: 'Đã xác nhận', cls: 'confirmed' },
  DangGiao: { label: 'Đang giao', cls: 'shipping' },
  DaGiao: { label: 'Đã giao', cls: 'delivered' },
  DaHuy: { label: 'Đã hủy', cls: 'cancelled' }
}

function statusLabel(status) { return STATUS_MAP[status]?.label || status }
function statusClass(status) { return STATUS_MAP[status]?.cls || '' }

const timelineSteps = computed(() => [
  { key: 'ChoXacNhan', label: 'Đặt hàng', time: props.order?.timeline?.pending },
  { key: 'DaXacNhan', label: 'Đã xác nhận', time: props.order?.timeline?.confirmed },
  { key: 'DangGiao', label: 'Đang giao', time: props.order?.timeline?.shipping },
  { key: 'DaGiao', label: 'Đã giao', time: props.order?.timeline?.delivered },
])

const currentStepIndex = computed(() => {
  const orders = ['ChoXacNhan', 'DaXacNhan', 'DangGiaoHang', 'DaGiaoHang']
  return orders.indexOf(order?.value.trang_thai)
})

const subtotal = computed(() => {
  if (!orderDetail) return 0
  return order.tong_tien ?? orderDetail.value.reduce((s, i) => s + i.gia_ban * i.so_luong, 0)
})

function paymentLabel(method) {
  return { "TienMat": 'Thanh toán khi nhận hàng', "ChuyenKhoan": 'Chuyển khoản ngân hàng'}[method] || method
}

function formatPrice(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
}

function formatDate(v) {
  if (!v) return ''
  try {
    return new Date(v).toLocaleString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })
  } catch {
    return v
  }
}

function mergeProductsAndCart(products, cartData) {
  // Tạo Map để tra cứu nhanh số lượng và giá bán theo ma_sp
  const productMap = new Map(
    products.map(item => [item.ma_sp, { ten_sp: item.ten_sp }])
  );

  // Lọc và merge dữ liệu
  return cartData
    .filter(p => productMap.has(p.ma_sp))
    .map(p => ({
      ...p,
      ...productMap.get(p.ma_sp)
    }));
}

async function confirmCancel() {
  props.popsuccess("Để hủy đơn quý khách vui lòng liên hệ tổng đài! 0865160950")
  showConfirm.value = false
}
</script>

<style scoped>
.detail-view {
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
  padding: 32px 20px 60px;
}

.wrap {
  max-width: 720px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.back-btn {
  background: none;
  border: none;
  color: var(--muted);
  font-size: 13.5px;
  cursor: pointer;
  padding: 0;
  margin-bottom: 4px;
}
.back-btn:hover { color: var(--ink); }

.page-head { margin-bottom: 4px; }

.head-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.head-row h1 {
  font-family: 'Fraunces', serif;
  font-weight: 700;
  font-size: 24px;
}

.order-date {
  font-size: 13px;
  color: var(--muted);
}

.status {
  font-size: 12.5px;
  font-weight: 600;
  padding: 5px 12px;
  border-radius: 999px;
  white-space: nowrap;
  flex-shrink: 0;
}
.status.pending { background: #F5E7C4; color: #8A6A1B; }
.status.confirmed { background: var(--amber-soft); color: var(--amber); }
.status.shipping { background: #DCE6F5; color: #375C99; }
.status.delivered { background: #DEEBD8; color: var(--sage); }
.status.cancelled { background: #F3DEDE; color: #B33A3A; }

.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
}

.card-title {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 16px;
  margin-bottom: 16px;
}

/* Timeline */
.timeline {
  display: flex;
  justify-content: space-between;
  gap: 4px;
}

.tl-step {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  flex: 1;
  position: relative;
  text-align: center;
}

.tl-step:not(:last-child)::after {
  content: '';
  position: absolute;
  top: 6px;
  left: 50%;
  width: 100%;
  height: 2px;
  background: var(--line);
  z-index: 0;
}

.tl-step.done:not(:last-child)::after {
  background: var(--amber);
}

.tl-dot {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: var(--line);
  z-index: 1;
  border: 2px solid var(--panel);
}

.tl-step.done .tl-dot { background: var(--amber); }
.tl-step.current .tl-dot { background: var(--ink); box-shadow: 0 0 0 4px var(--amber-soft); }
.tl-step.cancelled .tl-dot { background: #B33A3A; }

.tl-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.tl-label {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--muted);
}
.tl-step.done .tl-label { color: var(--ink); }

.tl-time {
  font-size: 11px;
  color: var(--muted);
}

/* Banner hủy đơn — điểm nhấn nổi bật */
.cancel-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  background: #FBF3E6;
  border: 1px solid #E8CE9C;
  border-radius: 16px;
  padding: 18px 20px;
}

.cancel-text {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.cancel-icon { font-size: 22px; flex-shrink: 0; }

.cancel-title {
  font-weight: 700;
  font-size: 14.5px;
  color: var(--ink);
  margin-bottom: 2px;
}

.cancel-desc {
  font-size: 12.5px;
  color: var(--muted);
}

.cancel-btn {
  padding: 11px 20px;
  border: none;
  border-radius: 10px;
  background: #B33A3A;
  color: #fff;
  font-size: 13.5px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
  flex-shrink: 0;
  transition: background .15s ease;
}
.cancel-btn:hover:not(:disabled) { background: #962F2F; }
.cancel-btn:disabled { opacity: .6; cursor: not-allowed; }

.cancelled-banner {
  display: flex;
  align-items: center;
  gap: 10px;
  background: #F3DEDE;
  color: #B33A3A;
  border-radius: 12px;
  padding: 14px 18px;
  font-size: 13.5px;
  font-weight: 500;
}

.cancel-error {
  font-size: 13px;
  color: #B33A3A;
  background: #FBEAEA;
  border: 1px solid #E9C6C6;
  border-radius: 10px;
  padding: 10px 14px;
}

/* Sản phẩm */
.items {
  display: flex;
  flex-direction: column;
  gap: 14px;
  margin-bottom: 16px;
}

.item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.item-emoji { font-size: 22px; flex-shrink: 0; }

.item-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.item-name {
  font-size: 14px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.item-qty {
  font-size: 12px;
  color: var(--muted);
}

.item-price {
  font-size: 14px;
  font-weight: 600;
  flex-shrink: 0;
  font-variant-numeric: tabular-nums;
}

.totals {
  border-top: 1px solid var(--line);
  padding-top: 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.row {
  display: flex;
  justify-content: space-between;
  font-size: 13.5px;
  color: var(--muted);
}
.row .discount { color: var(--sage); }
.row.total {
  color: var(--ink);
  font-weight: 700;
  font-size: 16px;
  margin-top: 4px;
}

/* Thông tin giao hàng / thanh toán */
.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.info-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin: 0;
}

.info-row {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.info-row dt {
  font-size: 12px;
  color: var(--muted);
}

.info-row dd {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--ink);
}

/* Rỗng / skeleton */
.empty {
  text-align: center;
  padding: 60px 20px;
}
.empty .icon { font-size: 32px; margin-bottom: 10px; }
.empty .title { font-family: 'Fraunces', serif; font-size: 16px; margin-bottom: 14px; }

.skeleton-page { display: flex; flex-direction: column; gap: 16px; }
.sk-card, .sk-line {
  background: linear-gradient(90deg, var(--line) 0%, #EFEAE0 50%, var(--line) 100%);
  background-size: 200% 100%;
  animation: shimmer 1.4s infinite;
  border-radius: 12px;
}
.sk-card { height: 90px; }
@keyframes shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }

/* Modal xác nhận hủy */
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

.confirm-modal {
  background: var(--panel);
  border-radius: 18px;
  padding: 26px;
  width: 100%;
  max-width: 340px;
  text-align: center;
  box-shadow: 0 30px 70px -20px rgba(28, 27, 26, 0.4);
}

.confirm-icon { font-size: 28px; margin-bottom: 8px; }

.confirm-modal h3 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 17px;
  margin-bottom: 8px;
}

.confirm-modal p {
  font-size: 13px;
  color: var(--muted);
  line-height: 1.5;
  margin-bottom: 20px;
}

.confirm-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.keep-btn {
  padding: 12px;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: none;
  color: var(--ink);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}
.keep-btn:hover:not(:disabled) { background: var(--paper); }

.confirm-cancel-btn {
  padding: 12px;
  border-radius: 10px;
  border: none;
  background: #B33A3A;
  color: #fff;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease;
}
.confirm-cancel-btn:hover:not(:disabled) { background: #962F2F; }
.confirm-cancel-btn:disabled, .keep-btn:disabled { opacity: .6; cursor: not-allowed; }

.fade-enter-active, .fade-leave-active { transition: opacity .2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

@media (max-width: 640px) {
  .two-col { grid-template-columns: 1fr; }
  .cancel-banner { flex-direction: column; align-items: stretch; }
  .cancel-btn { width: 100%; }
}

@media (prefers-reduced-motion: reduce) {
  .sk-card, .sk-line, .fade-enter-active, .fade-leave-active { animation: none; transition: none; }
}
</style>
