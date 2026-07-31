<template>
  <div class="order-list">
    <div class="list-head">
      <h2>Đơn hàng của tôi</h2>
      <span class="count" v-if="myOrder.length">{{ myOrder.length }} đơn hàng</span>
    </div>

    <!-- Trạng thái đang tải -->
    <div v-if="loading" class="skeleton-wrap">
      <div class="skeleton-card" v-for="n in 3" :key="n">
        <div class="sk-line" style="width: 40%"></div>
        <div class="sk-line" style="width: 60%"></div>
        <div class="sk-line" style="width: 30%"></div>
      </div>
    </div>

    <!-- Không có đơn hàng -->
    <div v-else-if="!myOrder.length" class="empty">
      <div class="icon">📦</div>
      <div class="title">Chưa có đơn hàng nào</div>
      <div class="desc">Các đơn hàng bạn đặt sẽ xuất hiện ở đây.</div>
    </div>

    <!-- Danh sách đơn hàng -->
    <div v-else class="orders">
      <div class="order-card" v-for="order in myOrder.slice().reverse()" :key="order.id">
        <div class="order-head" @click="toggle(order)">
          <div class="order-head-left">
            <span class="order-code">#{{ order.ma_don }} {{ order.ma_giam_gia }}</span>
            <span class="order-date">{{ formatDate(order.ngay_dat_don) }}</span>
          </div>

          <div class="order-head-right">
            <span class="status" :class="statusClass(order.trang_thai)">
              {{ statusLabel(order.trang_thai) }}
            </span>
            <span class="order-total">{{ formatPrice(order.thanh_tien) }}</span>
            <span class="chevron" :class="{ open: expanded.has(order.id) }">⌄</span>
          </div>
        </div>

        <Transition name="expand">
          <div class="order-body" v-if="expanded.has(order.ma_don)">
            <div class="order-items">
              <div class="order-item" v-for="item in order.items" :key="item.id">
                <span class="item-emoji">{{ item.emoji || '📦' }}</span>
                <span class="item-name">{{ item.ten_sp }}</span>
                <span class="item-qty">×{{ item.so_luong }}</span>
                <span class="item-price">{{ formatPrice(item.gia_ban * item.so_luong) }}</span>
              </div>
            </div>

            <div class="order-footer">
              <div class="footer-info" v-if="order.address">
                <span class="icon">📍</span>
                <span>{{ order.address }}</span>
              </div>

              <div class="footer-actions">
                <button
                  v-if="order.trang_thai === 'pending'"
                  class="action-btn cancel"
                  @click.stop="$emit('cancel-order', order)"
                >
                  Hủy đơn
                </button>
                <button
                  v-if="order.status === 'delivered'"
                  class="action-btn reorder"
                  @click.stop="$emit('reorder', order)"
                >
                  Mua lại
                </button>
                <RouterLink 
                  :to="{ name: 'OrderDetail', params: { id: order.ma_don } }" 
                  class="action-btn detail">
                  Xem chi tiết
                </RouterLink>
              </div>
            </div>
          </div>
        </Transition>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

// Cấu trúc mỗi order mong đợi từ backend:
// { id, code, createdAt, status: 'pending'|'confirmed'|'shipping'|'delivered'|'cancelled',
//   total, address, items: [{ id, name, price, qty, emoji }] }
const props = defineProps({
  orders: {
    type: Array,
    default: () => []
  },
  loading: {
    type: Boolean,
    default: false
  },
  products:{
    type:Array,
    required:true
  },
})

const myOrder = ref(props.orders)
const expanded = ref(new Set())

function toggle(order) {
  console.log(order.ma_don)
  if (expanded.value.has(order.ma_don)) {
    expanded.value.delete(order.ma_don)
  } else {
    expanded.value.add(order.ma_don)
    const item = JSON.parse(localStorage.getItem(order.ma_don))
    const temp = mergeProductsAndCart(props.products,item)
    myOrder.value.find(od => od.ma_don === order.ma_don).items = temp
  }
  // Set không tự trigger reactivity sâu trong mọi trường hợp, tạo Set mới để đảm bảo re-render
  expanded.value = new Set(expanded.value)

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

const STATUS_MAP = {
  ChoXacNhan: { label: 'Chờ xác nhận', cls: 'pending' },
  DaXacNhan: { label: 'Đã xác nhận', cls: 'confirmed' },
  DangGiaoHang: { label: 'Đang giao', cls: 'shipping' },
  DaGiaoHang: { label: 'Đã giao', cls: 'delivered' },
  DaHuy: { label: 'Đã hủy', cls: 'cancelled' }
}

function statusLabel(status) {
  return STATUS_MAP[status]?.label || status
}
function statusClass(status) {
  return STATUS_MAP[status]?.cls || ''
}

function formatPrice(v) {
  return v.toLocaleString('vi-VN') + '₫'
}

function formatDate(v) {
  try {
    return new Date(v).toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric' })
  } catch {
    return v
  }
}
</script>

<style scoped>
.order-list {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;

  font-family: 'Inter', sans-serif;
  color: var(--ink);
  width: 100%;
  max-width: 640px;
}

.list-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 18px;
}

.list-head h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 20px;
}

.count {
  font-size: 13px;
  color: var(--muted);
}

.orders {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.order-card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 14px;
  overflow: hidden;
}

.order-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 18px;
  cursor: pointer;
  gap: 12px;
}

.order-head-left {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.order-code {
  font-family: 'IBM Plex Mono', monospace;
  font-size: 13.5px;
  font-weight: 700;
}

.order-date {
  font-size: 12px;
  color: var(--muted);
}

.order-head-right {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.status {
  font-size: 12px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 999px;
  white-space: nowrap;
}
.status.pending { background: #F5E7C4; color: #8A6A1B; }
.status.confirmed { background: var(--amber-soft); color: var(--amber); }
.status.shipping { background: #DCE6F5; color: #375C99; }
.status.delivered { background: #DEEBD8; color: var(--sage); }
.status.cancelled { background: #F3DEDE; color: #B33A3A; }

.order-total {
  font-weight: 700;
  font-size: 14px;
  font-variant-numeric: tabular-nums;
}

.chevron {
  color: var(--muted);
  transition: transform .2s ease;
  font-size: 14px;
}
.chevron.open { transform: rotate(180deg); }

.order-body {
  border-top: 1px solid var(--line);
  padding: 14px 18px 18px;
}

.order-items {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 14px;
}

.order-item {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13.5px;
}

.item-emoji {
  font-size: 16px;
  flex-shrink: 0;
}

.item-name {
  flex: 1;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--ink);
}

.item-qty {
  color: var(--muted);
  flex-shrink: 0;
}

.item-price {
  flex-shrink: 0;
  font-variant-numeric: tabular-nums;
  color: var(--ink);
  font-weight: 500;
}

.order-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-top: 12px;
  border-top: 1px dashed var(--line);
}

.footer-info {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--muted);
  min-width: 0;
}

.footer-actions {
  display: flex;
  gap: 8px;
  margin-left: auto;
}

.action-btn {
  padding: 8px 14px;
  border-radius: 8px;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid var(--line);
  background: none;
  color: var(--ink);
  transition: background .15s ease, border-color .15s ease;
  white-space: nowrap;
}
.action-btn:hover { background: var(--paper); }
.action-btn.detail { background: var(--ink); color: var(--paper); border-color: var(--ink); }
.action-btn.detail:hover { background: var(--amber); border-color: var(--amber); }
.action-btn.cancel:hover { border-color: #B33A3A; color: #B33A3A; }
.action-btn.reorder:hover { border-color: var(--sage); color: var(--sage); }

/* Trạng thái rỗng */
.empty {
  text-align: center;
  padding: 48px 20px;
  color: var(--muted);
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 14px;
}
.empty .icon { font-size: 30px; margin-bottom: 8px; }
.empty .title { font-family: 'Fraunces', serif; font-size: 16px; color: var(--ink); margin-bottom: 4px; }
.empty .desc { font-size: 13px; }

/* Skeleton khi đang tải */
.skeleton-wrap {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.skeleton-card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 14px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sk-line {
  height: 12px;
  border-radius: 6px;
  background: linear-gradient(90deg, var(--line) 0%, #EFEAE0 50%, var(--line) 100%);
  background-size: 200% 100%;
  animation: shimmer 1.4s infinite;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}

.expand-enter-active, .expand-leave-active {
  transition: opacity .18s ease;
}
.expand-enter-from, .expand-leave-to { opacity: 0; }

@media (prefers-reduced-motion: reduce) {
  .sk-line, .expand-enter-active, .expand-leave-active, .chevron { animation: none; transition: none; }
}

@media (max-width: 480px) {
  .order-head-right { gap: 8px; }
  .footer-actions { width: 100%; justify-content: flex-start; margin-left: 0; }
}
</style>
