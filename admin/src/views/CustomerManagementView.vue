<template>
  <div class="customer-mgmt">
    <div class="toolbar">
      <div class="search-wrap">
        <span class="search-icon">🔍</span>
        <input type="text" v-model="searchTerm" placeholder="Tìm theo tên, email hoặc SĐT..." />
      </div>
      <select v-model="statusFilter" class="filter-select">
        <option value="">Tất cả trạng thái</option>
        <option value="DangHoatDong">Đang hoạt động</option>
        <option value="DaKhoa">Đã khóa</option>
      </select>
    </div>

    <div class="table-card">
      <table v-if="filteredCustomers.length">
        <thead>
          <tr>
            <th>Khách hàng</th>
            <th>Liên hệ</th>
            <th>Đơn hàng</th>
            <th>Tổng chi tiêu</th>
            <th>Ngày tham gia</th>
            <th>Trạng thái</th>
            <th class="col-actions"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in filteredCustomers" :key="c.id">
            <td>
              <div class="customer-cell">
                <div class="avatar">{{ initials(c.ho_ten) }}</div>
                <span class="c-name">{{ c.ho_ten }}</span>
              </div>
            </td>
            <td>
              <div class="contact-cell">
                <span>{{ c.email }}</span>
                <span class="muted">{{ c.so_dien_thoai }}</span>
              </div>
            </td>
            <td class="center">{{ c.tong_so_don }}</td>
            <td class="mono">{{ formatPrice(c.tong_chi_tieu) }}</td>
            <td class="muted">{{ formatDate(c.tao_luc) }}</td>
            <td>
              <span class="status" :class="c.trang_thai">
                {{ c.trang_thai === 'DangHoatDong' ? 'Đang hoạt động' : 'Đã khóa' }}
              </span>
            </td>
            <td class="col-actions">
              <button
                class="row-btn"
                :class="{ danger: c.trang_thai === 'active' }"
                @click="toggleBlock(c)"
                :title="c.trang_thai === 'DangHoatDong' ? 'Khóa tài khoản' : 'Mở khóa'"
              >
                {{ c.trang_thai === 'DangHoatDong' ? '🔒' : '🔓' }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>

      <div v-else class="empty">
        <div class="icon">👥</div>
        <div class="title">Không tìm thấy khách hàng</div>
        <div class="desc">Thử đổi từ khóa tìm kiếm hoặc bộ lọc.</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { GetAllUser,LockUser } from '../services/adminService'

const customers = ref([])


onMounted(async () => { 
  const data = await GetAllUser()


  customers.value = data.user

  
})

const props = defineProps({
  // Hàm gọi API khóa/mở khóa tài khoản thật
  NoticeError:{type:Function,required:true},
  NoticeSuccess:{type:Function,required:true},
})

const emit = defineEmits(['view-detail', 'status-changed'])

const searchTerm = ref('')
const statusFilter = ref('')

const filteredCustomers = computed(() => {
  return customers.value.filter(c => {
    const term = searchTerm.value.toLowerCase()
    const matchSearch = !term ||
      c.ho_ten.toLowerCase().includes(term) ||
      c.email.toLowerCase().includes(term) ||
      c.so_dien_thoai.includes(term)
    const matchStatus = !statusFilter.value || c.trang_thai === statusFilter.value
    return matchSearch && matchStatus
  })
})

async function toggleBlock(customer) {
  const newStatus = customer.trang_thai === 'DangHoatDong' ? 'DaKhoa' : 'DangHoatDong'
  const oldStatus = customer.trang_thai

  const lockuser = await LockUser(customer.nguoi_dung_id,newStatus)

  if(lockuser.status === 'success') {
    customer.trang_thai = newStatus
    props.NoticeSuccess("Đã đổi trạng thái tài khoản thành " + newStatus)
  } else {
    props.NoticeError(lockuser.error)
  }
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
  try {
    return new Date(v).toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric' })
  } catch {
    return v
  }
}
</script>

<style scoped>
.customer-mgmt {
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
  gap: 10px;
  flex-wrap: wrap;
}

.search-wrap {
  position: relative;
  flex: 1;
  min-width: 220px;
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

.filter-select {
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
  font-size: 13.5px;
  color: var(--ink);
  outline: none;
  cursor: pointer;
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

.customer-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--amber-soft);
  color: var(--amber);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
  flex-shrink: 0;
}

.c-name { font-weight: 500; }

.contact-cell {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.muted { color: var(--muted); font-size: 12.5px; }

.center { text-align: center; }

.mono { font-variant-numeric: tabular-nums; }

.status {
  font-size: 11.5px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 999px;
  white-space: nowrap;
}
.status.active { background: #DEEBD8; color: var(--sage); }
.status.blocked { background: #F3DEDE; color: #B33A3A; }

.col-actions { text-align: right; white-space: nowrap; }

.row-btn {
  background: none;
  border: none;
  cursor: pointer;
  font-size: 14px;
  padding: 6px;
  border-radius: 6px;
}
.row-btn:hover { background: var(--amber-soft); }
.row-btn.danger:hover { background: #F3DEDE; }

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
