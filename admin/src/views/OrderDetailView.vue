<template>
  <div class="order-detail">


    <template v-if="order">
      <header class="page-head">
        <button class="back-btn" @click="Back">← Danh sách đơn hàng</button>
        <div class="head-row">
          <div>
            <h1>Đơn hàng #{{ order.ma_don }}</h1>
            <span class="order-date">Đặt ngày {{ formatDate(order.ngay_dat_don) }}</span>
          </div>
          <div class="head-actions">
            <button class="print-btn" @click="handleDeleteOrder(order)">Xóa đơn</button>
            <span class="status" :class="statusClass(order.status)">{{ statusLabel(order.status) }}</span>
          </div>
        </div>
      </header>

      <div class="two-col">
        <!-- Cột trái: nội dung chính -->
        <div class="main-col">
          <!-- Cập nhật trạng thái -->
          <section class="card">
            <h2 class="card-title">Cập nhật trạng thái</h2>
            <div class="status-update-row">
              <select v-model="pendingStatus" class="status-select" :disabled="order.trang_thai === 'cancelled'">
                <option value="ChoXacNhan">Chờ xác nhận</option>
                <option value="DaXacNhan">Đã xác nhận</option>
                <option value="DangGiaoHang">Đang giao</option>
                <option value="DaGiaoHang">Đã giao</option>
                <option value="DaHuy">Đã hủy</option>
              </select>
              <button
                class="update-btn"
                :disabled="pendingStatus === order.trang_thai || updating"
                @click="handleUpdateStatus(order,pendingStatus)"
              >
                {{ updating ? 'Đang lưu...' : 'Cập nhật' }}
              </button>
            </div>
            <p v-if="updateError" class="update-error">{{ updateError }}</p>
          </section>
          <section class="card">
            <h2 class="card-title">Cập nhật phương thức thanh toán</h2>
            <div class="status-update-row">
              <select v-model="PayMethod" class="status-select" :disabled="order.trang_thai === 'cancelled'">
                <option value="TienMat">Tiền Mặt</option>
                <option value="ChuyenKhoan">Chuyển Khoản</option>
                
              </select>
              <button
                class="update-btn"
                :disabled="PayMethod === order.phuong_thuc_thanh_toan || updating"
                @click="handleUpdatePayMethod(order,PayMethod)"
              >
                {{ updating ? 'Đang lưu...' : 'Cập nhật' }}
              </button>
            </div>
            <p v-if="updateError" class="update-error">{{ updateError }}</p>
          </section>

          <!-- Sản phẩm -->
          <section class="card">
            <h2 class="card-title">Sản phẩm</h2>
            <div class="items">
              <div class="item" v-for="item in order_detail" :key="item.ma_don">
                <span class="item-emoji">{{ item.emoji || '📦' }}</span>
                <div class="item-info">
                  <span class="item-name">{{ item.ten_sp }}</span>
                  <span class="item-qty">SL: {{ item.so_luong }} × {{ formatPrice(item.gia_ban) }}</span>
                </div>
                <span class="item-price">{{ formatPrice(item.gia_ban * item.so_luong) }}</span>
              </div>
            </div>

            <div class="totals">
              <div class="row"><span>Tạm tính</span><span>{{ formatPrice(subtotal) }}</span></div>
              <div class="row"><span>Phí vận chuyển</span><span>{{ order.phi_van_chuyen  === 0 ? 'Miễn phí' : formatPrice(order.phi_van_chuyen) }}</span></div>
              <div class="row" v-if="order.chiet_khau"><span>Giảm giá</span><span class="discount">−{{ formatPrice(order.chiet_khau) }}</span></div>
              <div class="row total"><span>Tổng cộng</span><span>{{ formatPrice(subtotal + order.phi_van_chuyen - order.chiet_khau) }}</span></div>
            </div>
          </section>

          <!-- Ghi chú nội bộ, chỉ admin thấy -->
          <section class="card">
            <h2 class="card-title">Ghi chú nội bộ</h2>
            <textarea
              v-model="internalNote"
              rows="3"
              placeholder="Ghi chú riêng cho đơn hàng này (khách không thấy)..."
            ></textarea>
            <button class="save-note-btn" @click="handleSaveNote" :disabled="savingNote">
              {{ savingNote ? 'Đang lưu...' : 'Lưu ghi chú' }}
            </button>
          </section>
        </div>

        <!-- Cột phải: thông tin khách hàng -->
        <div class="side-col">
          <section class="card">
            <h2 class="card-title">Khách hàng</h2>
            <div class="customer-block">
              <div class="avatar">{{ initials(order.ho_ten) }}</div>
              <div class="customer-text">
                <span class="c-name">{{ order.ho_ten }}</span>
                <span class="c-phone">{{ order.so_dien_thoai }}</span>
              </div>
            </div>
            <button class="view-customer-btn" @click="ViewCustomer">Xem hồ sơ khách hàng →</button>
          </section>

          <section class="card">
            <h2 class="card-title">Giao hàng</h2>
            <dl class="info-list">
              <div class="info-row"><dt>Người nhận</dt><dd>{{ order.ho_ten }}</dd></div>
              <div class="info-row" v-if="order_detail_address.dia_chi"><dt>Địa chỉ</dt><dd>{{ order_detail_address.dia_chi }}</dd></div>
              <div class="info-row" v-if="order_detail_address.ghi_chu"><dt>Ghi chú của khách</dt><dd>{{ order_detail_address.ghi_chu }}</dd></div>
            </dl>
          </section>

          <section class="card">
            <h2 class="card-title">Thanh toán</h2>
            <dl class="info-list">
              <div class="info-row"><dt>Phương thức</dt><dd>{{ paymentLabel(order.phuong_thuc_thanh_toan) }}</dd></div>
              
            </dl>
          </section>
        </div>
      </div>
    </template>

    <div v-else class="empty">
      <div class="icon">🔍</div>
      <div class="title">Không tìm thấy đơn hàng</div>
      <button class="back-btn" @click="$emit('back')">← Quay lại danh sách</button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { GetOrderDetailByCode,GetAllProduct,GetOrderByCode, UpdateOrderStatus,DeleteOrder,UpdateOrderPayMethod } from '../services/adminService'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

const props = defineProps({
  NoticeError:{type:Function,required:true},
  NoticeSuccess:{type:Function,required:true},
})


const order_detail = ref([])
const order_detail_address = ref({})
const order = ref({})
const ma_don = route.params.madon




onMounted(async () => {

  const data = await GetOrderDetailByCode(ma_don)

  const products = await GetAllProduct()

  const order_data = await GetOrderByCode(ma_don)

  order_detail_address.value = data.order_detail.Diachi


  order.value = order_data.order
  
  order_detail.value = mergeProductsAndCart(products.product,data.order_detail.ChiTiet)

})



const PayMethod = ref(order.phuong_thuc_thanh_toan)
const pendingStatus = ref(order?.trang_thai || 'pending')
const updating = ref(false)
const updateError = ref('')

const internalNote = ref(order?.internalNote || '')
const savingNote = ref(false)

watch(() => order, (o) => {
  if (o) {
    pendingStatus.value = o.status
    internalNote.value = o.internalNote || ''
  }
}, { immediate: true })

const STATUS_MAP = {
  pending: { label: 'Chờ xác nhận', cls: 'pending' },
  confirmed: { label: 'Đã xác nhận', cls: 'confirmed' },
  shipping: { label: 'Đang giao', cls: 'shipping' },
  delivered: { label: 'Đã giao', cls: 'delivered' },
  cancelled: { label: 'Đã hủy', cls: 'cancelled' }
}
function statusLabel(s) { return STATUS_MAP[s]?.label || s }
function statusClass(s) { return STATUS_MAP[s]?.cls || '' }

const subtotal = computed(() => {
  if (!order_detail) return 0
  return  order_detail.value.reduce((s, i) => s + i.gia_ban * i.so_luong, 0)
})

function paymentLabel(method) {
  return { cod: 'Thanh toán khi nhận hàng', bank: 'Chuyển khoản ngân hàng', ewallet: 'Ví điện tử' }[method] || method
}

function initials(name) {
  const parts = (name || '').trim().split(' ').filter(Boolean)
  const first = parts[0]?.[0] || ''
  const last = parts.length > 1 ? parts[parts.length - 1][0] : ''
  return (first + last).toUpperCase()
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


async function handleUpdateStatus(od,status) {
    const statusChange = await UpdateOrderStatus(od.ma_don, status)
    const oldStatus = od.trang_thai

    if (statusChange.status === "success") {
    props.NoticeSuccess("Chuyển trạng thái đơn từ " + oldStatus + " thành " + status)
    od.trang_thai = status
  } else {
    od.trang_thai = oldStatus
  }
}

async function handleUpdatePayMethod(od,Paymethod) {
  const methodChange = await UpdateOrderPayMethod(od.ma_don, Paymethod)
    const oldmethod = od.phuong_thuc_thanh_toan

    if (methodChange.status === "success") {
    props.NoticeSuccess("Chuyển phương thức thanh toán từ " + oldmethod + " thành " + Paymethod)
    od.phuong_thuc_thanh_toan = Paymethod
  } else {
    od.phuong_thuc_thanh_toan = oldmethod
  }
}

function ViewCustomer(){
    router.push('/admin/customers')
}

function Back() {
  router.back()
}

async function handleDeleteOrder(od) {
  const res = await DeleteOrder(od.ma_don)

  if(res.status === 'success') {
    props.NoticeSuccess(res.message)
    router.back()
  } else {
    props.NoticeError(res.error)
  }
}
</script>

<style scoped>
.order-detail {
  --ink: #1C1B1A; --paper: #F6F3EE; --panel: #FFFFFF;
  --amber: #C7702A; --amber-soft: #F0DCC9; --sage: #6B7F5B; --line: #E4DFD6; --muted: #8A8377;

  font-family: 'Inter', sans-serif;
  color: var(--ink);
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.back-btn {
  background: none; border: none; color: var(--muted);
  font-size: 13.5px; cursor: pointer; padding: 0; margin-bottom: 4px;
}
.back-btn:hover { color: var(--ink); }

.head-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.head-row h1 { font-family: 'Fraunces', serif; font-weight: 700; font-size: 22px; }
.order-date { font-size: 13px; color: var(--muted); }

.head-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.print-btn {
  padding: 8px 14px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}
.print-btn:hover { background: var(--amber-soft); }

.status {
  font-size: 12.5px; font-weight: 600; padding: 5px 12px; border-radius: 999px; white-space: nowrap;
}
.status.pending { background: #F5E7C4; color: #8A6A1B; }
.status.confirmed { background: var(--amber-soft); color: var(--amber); }
.status.shipping { background: #DCE6F5; color: #375C99; }
.status.delivered { background: #DEEBD8; color: var(--sage); }
.status.cancelled { background: #F3DEDE; color: #B33A3A; }

.two-col {
  display: grid;
  grid-template-columns: 1.5fr 1fr;
  gap: 18px;
  align-items: start;
}

.main-col, .side-col {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 20px;
}

.card-title {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 15.5px;
  margin-bottom: 14px;
}

/* Cập nhật trạng thái */
.status-update-row {
  display: flex;
  gap: 10px;
}

.status-select {
  flex: 1;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  font-size: 13.5px;
  outline: none;
  cursor: pointer;
}
.status-select:focus { border-color: var(--amber); }

.update-btn {
  padding: 10px 18px;
  border: none;
  border-radius: 10px;
  background: var(--ink);
  color: var(--paper);
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}
.update-btn:hover:not(:disabled) { background: var(--amber); }
.update-btn:disabled { background: var(--line); color: var(--muted); cursor: not-allowed; }

.update-error {
  margin-top: 10px;
  font-size: 12.5px;
  color: #B33A3A;
}

/* Sản phẩm */
.items { display: flex; flex-direction: column; gap: 14px; margin-bottom: 16px; }
.item { display: flex; align-items: center; gap: 12px; }
.item-emoji { font-size: 20px; flex-shrink: 0; }
.item-info { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 2px; }
.item-name { font-size: 13.5px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.item-qty { font-size: 12px; color: var(--muted); }
.item-price { font-size: 13.5px; font-weight: 600; flex-shrink: 0; font-variant-numeric: tabular-nums; }

.totals { border-top: 1px solid var(--line); padding-top: 14px; display: flex; flex-direction: column; gap: 8px; }
.row { display: flex; justify-content: space-between; font-size: 13px; color: var(--muted); }
.row .discount { color: var(--sage); }
.row.total { color: var(--ink); font-weight: 700; font-size: 15px; margin-top: 4px; }

/* Ghi chú nội bộ */
textarea {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  font-family: 'Inter', sans-serif;
  font-size: 13.5px;
  outline: none;
  resize: none;
  margin-bottom: 10px;
}
textarea:focus { border-color: var(--amber); background: var(--panel); }

.save-note-btn {
  padding: 9px 16px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: none;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}
.save-note-btn:hover:not(:disabled) { background: var(--amber-soft); border-color: var(--amber); }
.save-note-btn:disabled { opacity: .6; cursor: not-allowed; }

/* Khách hàng */
.customer-block {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 14px;
}

.avatar {
  width: 40px; height: 40px; border-radius: 50%;
  background: var(--amber-soft); color: var(--amber);
  display: flex; align-items: center; justify-content: center;
  font-weight: 700; font-size: 14px; flex-shrink: 0;
}

.customer-text { display: flex; flex-direction: column; }
.c-name { font-size: 14px; font-weight: 600; }
.c-phone { font-size: 12.5px; color: var(--muted); }

.view-customer-btn {
  width: 100%;
  padding: 10px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: none;
  font-size: 13px;
  font-weight: 600;
  color: var(--amber);
  cursor: pointer;
}
.view-customer-btn:hover { background: var(--amber-soft); }

/* Thông tin */
.info-list { display: flex; flex-direction: column; gap: 12px; margin: 0; }
.info-row { display: flex; flex-direction: column; gap: 2px; }
.info-row dt { font-size: 12px; color: var(--muted); }
.info-row dd { font-size: 13.5px; font-weight: 500; }

.pay-status { font-size: 12.5px; font-weight: 600; color: var(--muted); }
.pay-status.paid { color: var(--sage); }

/* Trạng thái rỗng / tải */
.empty { text-align: center; padding: 60px 20px; }
.empty .icon { font-size: 32px; margin-bottom: 10px; }
.empty .title { font-family: 'Fraunces', serif; font-size: 16px; margin-bottom: 14px; }

.skeleton-page { display: flex; flex-direction: column; gap: 16px; }
.sk-card, .sk-line {
  background: linear-gradient(90deg, var(--line) 0%, #EFEAE0 50%, var(--line) 100%);
  background-size: 200% 100%;
  animation: shimmer 1.4s infinite;
  border-radius: 12px;
}
@keyframes shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }

@media (max-width: 860px) {
  .two-col { grid-template-columns: 1fr; }
}

@media (prefers-reduced-motion: reduce) {
  .sk-card, .sk-line { animation: none; }
}
</style>
