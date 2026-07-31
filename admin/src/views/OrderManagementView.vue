<template>
  <div class="order-mgmt">
    <div class="toolbar">
      <div class="search-wrap">
        <span class="search-icon">🔍</span>
        <input type="text" v-model="searchTerm" placeholder="Tìm theo mã đơn hoặc tên khách..." />
      </div>

      <div class="tabs">
        <button
          v-for="tab in statusTabs"
          :key="tab.value"
          class="tab"
          :class="{ active: statusFilter === tab.value }"
          @click="statusFilter = tab.value"
        >
          {{ tab.label }}
          <span class="tab-count" v-if="countByStatus(tab.value)">{{ countByStatus(tab.value) }}</span>
        </button>
      </div>
    </div>

    <div class="table-card">
      <table v-if="filteredOrders.length">
        <thead>
          <tr>
            <th>Mã đơn</th>
            <th>Khách hàng</th>
            <th>Ngày đặt</th>
            <th>Tổng tiền</th>
            <th>Trạng thái</th>
            <th class="col-actions"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="o in filteredOrders.slice().reverse()" :key="o.id">
            <td class="mono">#{{ o.ma_don }}</td>
            <td>
              <div class="customer-cell">
                <span class="c-name">{{ o.ho_ten }}</span>
                <span class="c-phone">{{ o.so_dien_thoai }}</span>
              </div>
            </td>
            <td class="muted">{{ formatDate(o.ngay_dat_don) }}</td>
            <td class="mono">{{ formatPrice(o.thanh_tien) }}</td>
            <td>
              <select
                class="status-select"
                :class="o.trang_thai"
                :value="o.trang_thai"
                @change="handleStatusChange(o, $event.target.value)"
                :disabled="o.trang_thai === 'cancelled'"
              >
                <option value="ChoXacNhan">Chờ xác nhận</option>
                <option value="DaXacNhan">Đã xác nhận</option>
                <option value="DangGiaoHang">Đang giao</option>
                <option value="DaGiaoHang">Đã giao</option>
                <option value="DaHuy">Đã hủy</option>
              </select>
            </td>
            <td class="col-actions">
              <RouterLink
                :to="`/admin/order-detail/${o.ma_don}`"
                class="row-btn"
                title="Xem chi tiết"
              >
              👁️
              </RouterLink>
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
import { ref, computed, onMounted } from 'vue'
import { GetAllOrder ,UpdateOrderStatus, GetOrderDetailByCode, GetAllProduct} from '../services/adminService'
import { useRouter } from 'vue-router'

const router = useRouter()

const order = ref([])

const props = defineProps({
  NoticeError:{type:Function,required:true},
  NoticeSuccess:{type:Function,required:true},
})

const emit = defineEmits(['view-detail', 'status-changed'])

const searchTerm = ref('')
const statusFilter = ref('')

const statusTabs = [
  { value: '', label: 'Tất cả' },
  { value: 'ChoXacNhan', label: 'Chờ xác nhận' },
  { value: 'DaXacNhan', label: 'Đã xác nhận' },
  { value: 'DangGiaoHang', label: 'Đang giao' },
  { value: 'DaGiaoHang', label: 'Đã giao' },
  { value: 'DaHuy', label: 'Đã hủy' },
]

onMounted(async () => {
    const data = await GetAllOrder()
    order.value = data.order
    if(data.status === 'success') {
      props.NoticeSuccess(data.message)
    } else {
      props.NoticeError(data.error)
    }
})

function countByStatus(status) {
  if (!status) return order.length
  return order.value.filter(o => o.trang_thai === status).length
}

const filteredOrders = computed(() => {
  return order.value.filter(o => {
    const term = searchTerm.value.toLowerCase()
    const matchSearch = !term || o.ma_don.toLowerCase().includes(term) || o.ho_ten.toLowerCase().includes(term)
    const matchStatus = !statusFilter.value || o.trang_thai === statusFilter.value
    return matchSearch && matchStatus
  })
})

async function handleStatusChange(order, newStatus) {
  const oldStatus = order.trang_thai
  order.trang_thai = newStatus

  const statusChange = await UpdateOrderStatus(order.ma_don,order.trang_thai)


  if (statusChange.status === "success") {
    props.NoticeSuccess("Chuyển trạng thái đơn từ " + oldStatus + " thành " + newStatus)
  } else {
    order.trang_thai = oldStatus
  }
}


function formatPrice(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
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
.order-mgmt {
  --ink: #1C1B1A; --paper: #F6F3EE; --panel: #FFFFFF;
  --amber: #C7702A; --amber-soft: #F0DCC9; --sage: #6B7F5B; --line: #E4DFD6; --muted: #8A8377;

  font-family: 'Inter', sans-serif;
  color: var(--ink);
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.toolbar {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.search-wrap {
  position: relative;
  max-width: 320px;
}

.search-icon {
  position: absolute;
  left: 12px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 13px;
  opacity: .6;
}

.search-wrap input {
  width: 100%;
  padding: 10px 12px 10px 34px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
  font-size: 13.5px;
  outline: none;
}
.search-wrap input:focus { border-color: var(--amber); }

.tabs {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.tab {
  padding: 8px 14px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--panel);
  color: var(--muted);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 6px;
  transition: background .15s ease, color .15s ease, border-color .15s ease;
}
.tab:hover { border-color: var(--amber); }
.tab.active { background: var(--ink); color: var(--paper); border-color: var(--ink); }

.tab-count {
  font-size: 11px;
  background: rgba(255,255,255,0.2);
  padding: 1px 6px;
  border-radius: 999px;
}
.tab:not(.active) .tab-count {
  background: var(--amber-soft);
  color: var(--amber);
}

.table-card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  overflow: hidden;
}

table { width: 100%; border-collapse: collapse; }

thead th {
  text-align: left;
  font-size: 12px;
  color: var(--muted);
  font-weight: 600;
  padding: 14px 16px;
  border-bottom: 1px solid var(--line);
  background: var(--paper);
}

tbody td {
  padding: 14px 16px;
  font-size: 13.5px;
  border-bottom: 1px solid var(--line);
  vertical-align: middle;
}
tbody tr:last-child td { border-bottom: none; }
tbody tr:hover { background: #FBFAF7; }

.mono { font-variant-numeric: tabular-nums; font-family: 'IBM Plex Mono', monospace; }
.muted { color: var(--muted); }

.customer-cell {
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.c-name { font-weight: 500; }
.c-phone { font-size: 12px; color: var(--muted); }

.status-select {
  font-size: 12.5px;
  font-weight: 600;
  padding: 6px 10px;
  border-radius: 999px;
  border: 1px solid transparent;
  cursor: pointer;
  outline: none;
  appearance: none;
}
.status-select.ChoXacNhan { background: #F5E7C4; color: #8A6A1B; }
.status-select.DaXacNhan { background: var(--amber-soft); color: var(--amber); }
.status-select.DangGiaoHang { background: #DCE6F5; color: #375C99; }
.status-select.DaGiaoHang { background: #DEEBD8; color: var(--sage); }
.status-select.DaHuy { background: #F3DEDE; color: #B33A3A; }
.status-select:disabled { cursor: not-allowed; opacity: .8; }

.col-actions { text-align: right; }

.row-btn {
  background: none;
  border: none;
  cursor: pointer;
  font-size: 14px;
  padding: 6px;
  border-radius: 6px;
}
.row-btn:hover { background: var(--amber-soft); }

.empty {
  text-align: center;
  padding: 50px 20px;
  color: var(--muted);
}
.empty .icon { font-size: 28px; margin-bottom: 8px; }
.empty .title { font-family: 'Fraunces', serif; font-size: 15px; color: var(--ink); margin-bottom: 4px; }
.empty .desc { font-size: 13px; }

@media (max-width: 700px) {
  .table-card { overflow-x: auto; }
  table { min-width: 650px; }
}
</style>
