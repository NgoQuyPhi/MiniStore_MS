<template>
  <div class="revenue-view">
    <!-- Chọn kiểu tra cứu -->
    <div class="toolbar">
      <div class="tabs">
        <button
          v-for="tab in periodTabs"
          :key="tab.value"
          class="tab"
          :class="{ active: period === tab.value }"
          @click="period = tab.value"
        >
          {{ tab.label }}
        </button>
      </div>

      <div class="period-controls">
        <!-- Theo ngày: chọn khoảng ngày -->
        <template v-if="period === 'day'">
          <input type="date" v-model="dayFrom" class="date-input" />
          <span class="dash">→</span>
          <input type="date" v-model="dayTo" class="date-input" />
        </template>

        <!-- Theo tháng: chọn năm + tháng -->
        <template v-else-if="period === 'month'">
          <select v-model.number="selectedYear" class="select-input">
            <option v-for="y in availableYears" :key="y" :value="y">{{ y }}</option>
          </select>
          <select v-model.number="selectedMonth" class="select-input">
            <option v-for="m in availableMonths" :key="m" :value="m">Tháng {{ m }}</option>
          </select>
        </template>

        <!-- Theo năm: chọn khoảng năm -->
        <template v-else>
          <select v-model.number="selectedYearForYear" class="select-input">
            <option v-for="y in availableYears" :key="y" :value="y">{{ y }}</option>
          </select>
        </template>

        <button class="apply-btn" @click="handleApply" :disabled="loading">
          {{ loading ? 'Đang tải...' : 'Tra cứu' }}
        </button>
      </div>
    </div>

    <p v-if="rangeError" class="range-error">{{ rangeError }}</p>

    <!-- Thẻ số liệu tổng hợp -->
    <div class="stat-grid">
      <StatCard icon="💰" label="Tổng doanh thu" :value="formatPrice(summary.tong_doanh_thu)"  />
      <StatCard icon="🧾" label="Tổng số đơn" :value="summary.tong_hoa_don" icon-bg="#DCE6F5" icon-color="#375C99" />
      <StatCard icon="📈" label="Giá trị đơn TB" :value="formatPrice(Math.round(summary.trung_binh_hoa_don))" icon-bg="#DEEBD8" icon-color="var(--sage)" />
    </div>

    <!-- Biểu đồ -->
    <section class="card">
      <div class="card-head">
        <h2>Biểu đồ doanh thu {{ periodLabel }}</h2>
        <span class="card-sub">{{ rangeLabel }}</span>
      </div>

      <div v-if="loading" class="chart-skeleton"></div>
      <BarChart v-else-if="chartData.length && (period === 'day' || period === 'month') " :data="chartData" :height="220" />
      <div v-else class="empty-chart">Không có dữ liệu trong khoảng thời gian này.</div>
    </section>

    <!-- Bảng chi tiết -->
    <section class="card">
      <div class="card-head">
        <h2>Chi tiết theo {{ periodUnitLabel }}</h2>
      </div>

      <div class="table-wrap" v-if="rows && (period === 'day' || period === 'month')">
        <table>
          <thead>
            <tr>
              <th>{{ periodUnitLabel }}</th>
              <th>Số đơn</th>
              <th>Doanh thu</th>
              <th>Giá trị TB / đơn</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows">
              <td class="mono">{{ row.Ngay }}</td>
              <td>{{ row.TongSoDon }}</td>
              <td class="mono">{{ formatPrice(row.TongDoanhThu) }}</td>
              <td class="mono muted">{{ formatPrice(row.TongSoDon ? (row.TongDoanhThu / row.TongSoDon).toFixed(0) : 0) }}</td>
            </tr>
          </tbody>
          <tfoot>
            <tr>
              <td>Tổng</td>
              <td>{{ rows.reduce((s, r) => s + r.TongSoDon, 0) }}</td>
              <td class="mono">{{ formatPrice(rows.reduce((s, r) => s + r.TongDoanhThu, 0)) }}</td>
              <td></td>
            </tr>
          </tfoot>
        </table>
      </div>

      <div v-else class="empty">
        <div class="icon">📊</div>
        <div class="title">Chưa có dữ liệu</div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import StatCard from '../component/StatCard.vue'
import BarChart from '../component/BarChart.vue'
import { GetDailyRevenue,GetMonthRevenue,GetYearRevenue } from '../services/adminService.js'

// Component này KHÔNG tự gọi API — nó nhận dữ liệu đã được component cha tổng hợp qua prop `rows`,
// và emit `query-change` mỗi khi người dùng đổi bộ lọc, để cha tự gọi API tương ứng.
//
// Cấu trúc `rows` mong đợi (đã được backend/cha tổng hợp sẵn theo đúng period):
// [{ label: '21/07' hoặc 'Tháng 7' hoặc '2026', orders: 12, revenue: 4250000 }, ...]

const loading = ref(true)

const rows = ref([])


const props = defineProps({

  NoticeError:{type:Function,required:true},
  NoticeSuccess:{type:Function,required:true},
})
const summary = ref({})


onMounted(async () => {
  const rowsData = await GetDailyRevenue(dayFrom.value,dayTo.value)
  if(rowsData.status === 'success') {
    props.NoticeSuccess("Tra Cứu thành công")
    rows.value = rowsData.data
    summary.value = rowsData.summary
    loading.value = false
  } else {
    props.NoticeError(rowsData.error)
    loading.value = false
  }
})



const periodTabs = [
  { value: 'day', label: 'Theo ngày' },
  { value: 'month', label: 'Theo tháng' },
  { value: 'year', label: 'Theo năm' },
]

const period = ref('day')
const rangeError = ref('')

const today = new Date()
const toISODate = (d) => d.toISOString().slice(0, 10)

const dayFrom = ref(toISODate(new Date(today.getFullYear(), today.getMonth(), today.getDate() - 6)))
const dayTo = ref(toISODate(today))

const currentYear = today.getFullYear()
const currentMonth = today.getMonth() + 1 // getMonth() trả về 0-11, +1 để thành 1-12
const availableYears = Array.from({ length: 6 }, (_, i) => currentYear - i)

const selectedYear = ref(currentYear)
const selectedMonth = ref(currentMonth)
const selectedYearForYear = ref(currentYear)


const periodLabel = computed(() => ({ day: 'theo ngày', month: 'theo tháng', year: 'theo năm' }[period.value]))
const periodUnitLabel = computed(() => ({ day: 'Ngày', month: 'Tháng', year: 'Năm' }[period.value]))

const rangeLabel = computed(() => {
  if (period.value === 'day') return `${formatDateVN(dayFrom.value)} — ${formatDateVN(dayTo.value)}`
  if (period.value === 'month') return `Năm ${selectedYear.value}`
  return selectedYearForYear.value
})


// Nếu năm đang chọn là năm hiện tại, chỉ cho chọn tới tháng hiện tại (không cho chọn tháng tương lai).
// Nếu chọn năm quá khứ, cho chọn đủ 12 tháng.
const availableMonths = computed(() => {
  const maxMonth = selectedYear.value === currentYear ? currentMonth : 12
  return Array.from({ length: maxMonth }, (_, i) => i + 1)
})

const chartData = computed(() => rows.value.map(r => ({ label: r.Ngay, value: r.TongDoanhThu })))


function validateRange() {
  rangeError.value = ''
  if (period.value === 'day') {
    if (dayFrom.value && dayTo.value && dayFrom.value > dayTo.value) {
      rangeError.value = 'Ngày bắt đầu phải trước ngày kết thúc.'
      return false
    }
  }
  return true
}

async function handleApply() {
  if (!validateRange()) return
  if(period.value === "day") {

  const rowsData = await GetDailyRevenue(dayFrom.value,dayTo.value)
  loading.value = true
  if(rowsData.status === 'success' && rowsData.data != null) {
    props.NoticeSuccess("Tra Cứu thành công")
    rows.value = rowsData.data
    summary.value = rowsData.summary
    loading.value = false
  } else {
    if(rowsData.error) {
      props.NoticeError(rowsData.error)
    } else {
      props.NoticeError("Khoảng thời gian vừa chọn không có phát sinh đơn hàng.")
    }
    loading.value = false
  }


  } else if(period.value == "month") {


    const rowsData = await GetMonthRevenue(selectedMonth.value,selectedYear.value)
    loading.value = true
    if(rowsData.status === 'success' && rowsData.data != null) {
      props.NoticeSuccess("Tra Cứu thành công")
      rows.value = rowsData.data
      summary.value = rowsData.summary
      console.log(rowsData.summary)
      loading.value = false
    } else {
      if(rowsData.error) {
      props.NoticeError(rowsData.error)
    } else {
      props.NoticeError("Khoảng thời gian vừa chọn không có phát sinh đơn hàng.")
    }
      loading.value = false
    }


  } else {
    console.log(selectedYearForYear.value)
    const rowsData = await GetYearRevenue(selectedYearForYear.value)
    console.log(rowsData)
    loading.value = true
    if(rowsData.status === 'success' && rowsData.data != null) {
      props.NoticeSuccess("Tra Cứu thành công")
      rows.value = rowsData.data
      summary.value = rowsData.summary
      console.log(rowsData.summary)
      loading.value = false
    } else {
      if(rowsData.error) {
      props.NoticeError(rowsData.error)
      } else {
      props.NoticeError("Khoảng thời gian vừa chọn không có phát sinh đơn hàng.")
      }
      loading.value = false
    }
  }


}

function formatPrice(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
}

function formatDateVN(iso) {
  if (!iso) return ''
  const [y, m, d] = iso.split('-')
  return `${d}/${m}/${y}`
}
</script>

<style scoped>
.revenue-view {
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

.tabs {
  display: flex;
  gap: 6px;
}

.tab {
  padding: 9px 16px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--panel);
  color: var(--muted);
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease, color .15s ease, border-color .15s ease;
}
.tab:hover { border-color: var(--amber); }
.tab.active { background: var(--ink); color: var(--paper); border-color: var(--ink); }

.period-controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.date-input, .select-input {
  padding: 9px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
  font-size: 13.5px;
  color: var(--ink);
  outline: none;
  cursor: pointer;
}
.date-input:focus, .select-input:focus { border-color: var(--amber); }

.dash { color: var(--muted); font-size: 13px; }

.apply-btn {
  padding: 9px 18px;
  border: none;
  border-radius: 10px;
  background: var(--ink);
  color: var(--paper);
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
}
.apply-btn:hover:not(:disabled) { background: var(--amber); }
.apply-btn:disabled { opacity: .6; cursor: not-allowed; }

.export-btn {
  padding: 9px 16px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
  color: var(--ink);
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
  margin-left: auto;
}
.export-btn:hover { background: var(--amber-soft); border-color: var(--amber); }

.range-error {
  font-size: 13px;
  color: #B33A3A;
  background: #FBEAEA;
  border: 1px solid #E9C6C6;
  border-radius: 10px;
  padding: 10px 14px;
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
}

.card-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 16px;
  flex-wrap: wrap;
  gap: 6px;
}

.card-head h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 16px;
}

.card-sub {
  font-size: 12.5px;
  color: var(--muted);
}

.chart-skeleton {
  height: 220px;
  border-radius: 12px;
  background: linear-gradient(90deg, var(--line) 0%, #EFEAE0 50%, var(--line) 100%);
  background-size: 200% 100%;
  animation: shimmer 1.4s infinite;
}
@keyframes shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }

.empty-chart {
  height: 220px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--muted);
  font-size: 13.5px;
}

.table-wrap { overflow-x: auto; }

table { width: 100%; border-collapse: collapse; }

thead th {
  text-align: left;
  font-size: 12px;
  color: var(--muted);
  font-weight: 600;
  padding: 12px 14px;
  border-bottom: 1px solid var(--line);
  background: var(--paper);
}

tbody td, tfoot td {
  padding: 12px 14px;
  font-size: 13.5px;
  border-bottom: 1px solid var(--line);
}
tbody tr:hover { background: #FBFAF7; }

tfoot td {
  font-weight: 700;
  border-bottom: none;
  border-top: 2px solid var(--line);
}

.mono { font-variant-numeric: tabular-nums; }
.muted { color: var(--muted); font-weight: 400; }

.empty {
  text-align: center;
  padding: 40px 20px;
  color: var(--muted);
}
.empty .icon { font-size: 26px; margin-bottom: 8px; }
.empty .title { font-family: 'Fraunces', serif; font-size: 14.5px; color: var(--ink); }

@media (max-width: 1100px) {
  .stat-grid { grid-template-columns: repeat(2, 1fr); }
}
@media (max-width: 560px) {
  .stat-grid { grid-template-columns: 1fr; }
  .export-btn { margin-left: 0; }
}
@media (prefers-reduced-motion: reduce) {
  .chart-skeleton { animation: none; }
}
</style>
