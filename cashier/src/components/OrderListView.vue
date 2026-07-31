<template>
  <div class="order-list-cashier">
    <div class="toolbar">
      <div class="search-wrap">
        <span class="search-icon">🔍</span>
        <input type="text" v-model="searchTerm" placeholder="Tìm theo mã đơn hoặc tên khách..." />
      </div>
      <select v-model="statusFilter" class="filter-select">
        <option value="">Tất cả trạng thái</option>
        <option value="pending">Chờ xác nhận</option>
        <option value="confirmed">Đã xác nhận</option>
        <option value="shipping">Đang giao</option>
        <option value="delivered">Đã giao</option>
        <option value="cancelled">Đã hủy</option>
      </select>
    </div>

    <div class="table-card">
      <table v-if="filteredOrders.length">
        <thead>
          <tr>
            <th>Mã đơn</th>
            <th>Khách hàng</th>
            <th>Giờ tạo</th>
            <th>Tổng tiền</th>
            <th>Trạng thái</th>
            <th class="col-actions"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="o in filteredOrders" :key="o.id">
            <td class="mono">#{{ o.code }}</td>
            <td>
              <div class="customer-cell">
                <span class="c-name">{{ o.customerName || 'Khách lẻ' }}</span>
                <span class="c-phone" v-if="o.customerPhone">{{ o.customerPhone }}</span>
              </div>
            </td>
            <td class="muted">{{ formatTime(o.createdAt) }}</td>
            <td class="mono">{{ formatPrice(o.total) }}</td>
            <td><span class="status" :class="o.status">{{ statusLabel(o.status) }}</span></td>
            <td class="col-actions">
              <button class="row-btn" @click="$emit('view-detail', o)" title="Xem chi tiết">👁️</button>
              <button
                class="row-btn"
                :disabled="!isEditable(o.status)"
                :title="isEditable(o.status) ? 'Sửa đơn hàng' : 'Không thể sửa đơn đã giao/đã hủy'"
                @click="$emit('edit-order', o)"
              >
                ✏️
              </button>
            </td>
          </tr>
        </tbody>
      </table>

      <div v-else class="empty">
        <div class="icon">🧾</div>
        <div class="title">Không có đơn hàng nào khớp</div>
        <div class="desc">Thử đổi bộ lọc hoặc từ khóa tìm kiếm.</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  orders: {
    type: Array,
    default: () => ([
      { id: 1, code: 'DH20260729A', customerName: 'Nguyễn Văn A', customerPhone: '0912345678', createdAt: '2026-07-29T09:15:00', total: 1250000, status: 'pending' },
      { id: 2, code: 'DH20260729B', customerName: '', customerPhone: '', createdAt: '2026-07-29T08:40:00', total: 340000, status: 'confirmed' },
      { id: 3, code: 'DH20260728C', customerName: 'Trần Thị B', customerPhone: '0987654321', createdAt: '2026-07-28T16:20:00', total: 890000, status: 'delivered' },
    ])
  }
})

defineEmits(['view-detail', 'edit-order'])

const searchTerm = ref('')
const statusFilter = ref('')

const STATUS_MAP = {
  pending: 'Chờ xác nhận',
  confirmed: 'Đã xác nhận',
  shipping: 'Đang giao',
  delivered: 'Đã giao',
  cancelled: 'Đã hủy'
}

function statusLabel(s) { return STATUS_MAP[s] || s }

// Đơn đã giao hoặc đã hủy thì không cho sửa nữa — tránh sửa nhầm đơn đã hoàn tất
function isEditable(status) {
  return status === 'pending' || status === 'confirmed'
}

const filteredOrders = computed(() => {
  return props.orders.filter(o => {
    const term = searchTerm.value.toLowerCase()
    const matchSearch = !term || o.code.toLowerCase().includes(term) || (o.customerName || '').toLowerCase().includes(term)
    const matchStatus = !statusFilter.value || o.status === statusFilter.value
    return matchSearch && matchStatus
  })
})

function formatPrice(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
}

function formatTime(v) {
  try {
    return new Date(v).toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit' })
  } catch {
    return v
  }
}
</script>

<style scoped>
.order-list-cashier {
  --ink: #1C1B1A; --paper: #F6F3EE; --panel: #FFFFFF;
  --amber: #C7702A; --amber-soft: #F0DCC9; --sage: #6B7F5B; --line: #E4DFD6; --muted: #8A8377;

  font-family: 'Inter', sans-serif;
  color: var(--ink);
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.toolbar {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.search-wrap { position: relative; flex: 1; min-width: 220px; }
.search-icon { position: absolute; left: 12px; top: 50%; transform: translateY(-50%); font-size: 13px; opacity: .6; }
.search-wrap input {
  width: 100%; padding: 10px 12px 10px 34px;
  border: 1px solid var(--line); border-radius: 10px;
  background: var(--panel); font-size: 13.5px; outline: none;
}
.search-wrap input:focus { border-color: var(--amber); }

.filter-select {
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
  font-size: 13.5px;
  cursor: pointer;
  outline: none;
}

.table-card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  overflow: hidden;
}

table { width: 100%; border-collapse: collapse; }

thead th {
  text-align: left; font-size: 12px; color: var(--muted); font-weight: 600;
  padding: 14px 16px; border-bottom: 1px solid var(--line); background: var(--paper);
}
tbody td { padding: 14px 16px; font-size: 13.5px; border-bottom: 1px solid var(--line); }
tbody tr:last-child td { border-bottom: none; }
tbody tr:hover { background: #FBFAF7; }

.mono { font-variant-numeric: tabular-nums; }
.muted { color: var(--muted); }

.customer-cell { display: flex; flex-direction: column; gap: 1px; }
.c-name { font-weight: 500; }
.c-phone { font-size: 12px; color: var(--muted); }

.status { font-size: 11.5px; font-weight: 600; padding: 4px 10px; border-radius: 999px; white-space: nowrap; }
.status.pending { background: #F5E7C4; color: #8A6A1B; }
.status.confirmed { background: var(--amber-soft); color: var(--amber); }
.status.shipping { background: #DCE6F5; color: #375C99; }
.status.delivered { background: #DEEBD8; color: var(--sage); }
.status.cancelled { background: #F3DEDE; color: #B33A3A; }

.col-actions { text-align: right; white-space: nowrap; }
.row-btn { background: none; border: none; cursor: pointer; font-size: 14px; padding: 6px; border-radius: 6px; }
.row-btn:hover:not(:disabled) { background: var(--amber-soft); }
.row-btn:disabled { opacity: .3; cursor: not-allowed; }

.empty { text-align: center; padding: 50px 20px; color: var(--muted); }
.empty .icon { font-size: 28px; margin-bottom: 8px; }
.empty .title { font-family: 'Fraunces', serif; font-size: 15px; color: var(--ink); margin-bottom: 4px; }
.empty .desc { font-size: 13px; }

@media (max-width: 700px) {
  .table-card { overflow-x: auto; }
  table { min-width: 600px; }
}
</style>
