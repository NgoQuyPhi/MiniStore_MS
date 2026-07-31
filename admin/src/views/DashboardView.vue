<template>
  <div class="dashboard">
    <!-- Thẻ số liệu -->
    <div class="stat-grid">
      <StatCard icon="💰" label="Doanh thu hôm nay" :value="formatPrice(Stats.RevenueToday)" :change="Stats.RevenueChange" />
      <StatCard icon="🧾" label="Đơn hàng mới" :value="Stats.NewOrders" :change="Stats.OrdersChange" icon-bg="#DCE6F5" icon-color="#375C99" />
      <StatCard icon="👥" label="Khách hàng mới" :value="Stats.NewCustomers" :change="Stats.CustomersChange" icon-bg="#DEEBD8" icon-color="var(--sage)" />
      <StatCard icon="⏳" label="Đơn chờ xác nhận" :value="Stats.PendingOrders" :change="null" icon-bg="#F5E7C4" icon-color="#8A6A1B" />
    </div>

    <!-- Biểu đồ doanh thu -->
    <section class="card chart-card">
      <div class="card-head">
        <h2>Doanh thu 7 ngày qua</h2>
        <span class="card-sub">Tổng: {{ formatPrice(weekTotal) }}</span>
      </div>
      <BarChart :data="ChartData" />
    </section>

    <div class="two-col">
      <!-- Sản phẩm bán chạy -->
      <section class="card">
        <div class="card-head">
          <h2>Sản phẩm bán chạy</h2>
        </div>
        <div class="top-products">
          <div class="tp-row" v-for="(p, i) in Hotsale" :key="p.id">
            <span class="tp-rank">{{ i + 1 }}</span>
            <span class="tp-emoji">{{ p.emoji }}</span>
            <div class="tp-info">
              <span class="tp-name">{{ p.ten_sp }}</span>
              <span class="tp-sold">Đã bán {{ p.da_ban }}</span>
            </div>
            <span class="tp-revenue">{{ formatPrice(p.da_ban * p.gia_ban) }}</span>
          </div>
        </div>
      </section>

      <!-- Đơn hàng cần xử lý -->
      <section class="card">
        <div class="card-head">
          <h2>Đơn hàng cần xử lý</h2>
          <RouterLink to="/admin/orders" class="link-btn">Xem tất cả →</RouterLink>
        </div>
        <div class="order-rows">
          <div class="order-row" v-for="o in PendingOrderList" :key="o.id">
            <div class="or-left">
              <span class="or-code">#{{ o.ma_don }}</span>
            </div>
            <span class="or-total">{{ formatPrice(o.thanh_tien) }}</span>
            <span class="status pending">Chờ xác nhận</span>
          </div>
          <div v-if="!PendingOrderList" class="empty-mini">Không có đơn nào cần xử lý 🎉</div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted,ref } from 'vue'
import StatCard from '../component/StatCard.vue'
import BarChart from '../component/BarChart.vue'
import { DashBoardSummary } from '../services/adminService.js'

const Stats = ref({})
const ChartData = ref([])
const PendingOrderList = ref([])
const Hotsale = ref([])

onMounted(async () => {
  const data = await DashBoardSummary()
  Stats.value = data.stats
  ChartData.value = MatchData(data.chart)
  PendingOrderList.value = data.pending_order
  Hotsale.value = data.hot_sale
  data.error.forEach(element => {
    if(element != ""){
      props.NoticeError(element)
    }
  });
})

const props = defineProps({
  NoticeError:{type:Function,required:true}
})

function MatchData(map) {
  const dayMap = {
    Monday: "T2",
    Tuesday: "T3",
    Wednesday: "T4",
    Thursday: "T5",
    Friday: "T6",
    Saturday: "T7",
    Sunday: "CN",
  };

  const order = [
    "Monday",
    "Tuesday",
    "Wednesday",
    "Thursday",
    "Friday",
    "Saturday",
    "Sunday",
  ];

  return order.map(day => ({
    label: dayMap[day],
    value: map[day] || 0, // nếu không có dữ liệu thì mặc định 0
  }));
}



defineEmits(['view-all-orders'])

const weekTotal = computed(() => ChartData.value.reduce((s, d) => s + d.value, 0))

function formatPrice(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
}
</script>

<style scoped>
.dashboard {
  --panel: #FFFFFF;
  --line: #E4DFD6;
  --muted: #8A8377;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --ink: #1C1B1A;

  display: flex;
  flex-direction: column;
  gap: 20px;
  font-family: 'Inter', sans-serif;
  color: var(--ink);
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
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.card-head h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 16px;
}

.card-sub {
  font-size: 13px;
  color: var(--muted);
}

.link-btn {
  background: none;
  border: none;
  color: var(--amber);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.two-col {
  display: grid;
  grid-template-columns: 1.1fr 1fr;
  gap: 20px;
}

/* Top products */
.top-products {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.tp-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.tp-rank {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--amber-soft);
  color: var(--amber);
  font-size: 11px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.tp-emoji { font-size: 18px; flex-shrink: 0; }

.tp-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.tp-name {
  font-size: 13.5px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.tp-sold {
  font-size: 11.5px;
  color: var(--muted);
}

.tp-revenue {
  font-size: 13.5px;
  font-weight: 700;
  flex-shrink: 0;
}

/* Order rows */
.order-rows {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.order-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.or-left {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
}

.or-code {
  font-family: 'IBM Plex Mono', monospace;
  font-size: 12.5px;
  font-weight: 700;
}

.or-name {
  font-size: 12px;
  color: var(--muted);
}

.or-total {
  font-size: 13.5px;
  font-weight: 600;
  flex-shrink: 0;
}

.status {
  font-size: 11.5px;
  font-weight: 600;
  padding: 4px 9px;
  border-radius: 999px;
  flex-shrink: 0;
}
.status.pending { background: #F5E7C4; color: #8A6A1B; }

.empty-mini {
  font-size: 13px;
  color: var(--muted);
  text-align: center;
  padding: 20px 0;
}

@media (max-width: 1100px) {
  .stat-grid { grid-template-columns: repeat(2, 1fr); }
  .two-col { grid-template-columns: 1fr; }
}

@media (max-width: 560px) {
  .stat-grid { grid-template-columns: 1fr; }
}
</style>
