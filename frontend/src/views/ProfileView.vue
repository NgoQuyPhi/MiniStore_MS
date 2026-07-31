<script setup>
import { computed, onMounted, ref,watch } from 'vue'
import { useRoute } from 'vue-router';
import EditUserProfile from '../components/EditUserProfile.vue'
import AppHeaderCom from '../components/AppHeaderCom.vue'
import OrderList from '../components/OrderList.vue';
import { GetOrderByUser } from '../services/orderService.js';
import { UpdateUserData } from '../services/userService.js';

const props = defineProps({
  products:{type:Array,required:true},
  isauth:{type :Boolean, required:true},
  session_id:{type:String, default: ''},
  user_data:{type:Object},
  popsuccess:{type:Function},
  poperror:{type:Function},
  changepass:{type:Function, default : null},
})

const isEditing = ref(false)   // trạng thái chỉnh sửa
const route = useRoute()
const MyOrder = ref([])

onMounted(async () => {

    const data = await GetOrderByUser()
    if(data.status === 'success') {
      data.order_data.forEach(od => {
      localStorage.setItem(od.Donhang.ma_don , JSON.stringify(od.ChiTiet))
      MyOrder.value.push(od.Donhang)
    })}
})


function EditUserInfo() {
  isEditing.value = !isEditing.value
}

</script>

<template>
  <div class="profile">
    <!-- Dữ liệu thật từ backend -->
    <div class="card">
      <div class="card-head">
        <div class="head-text">
          <h2>{{props.user_data.ho_ten || 'Chưa cập nhật tên' }}</h2>
        </div>
      </div>

      <dl class="info-list">
        <div class="info-row">
          <dt>
            <span class="icon">📞</span>
            Số điện thoại
          </dt>
          <dd>{{ props.user_data.so_dien_thoai || '—' }}</dd>
        </div>

        <div class="info-row">
          <dt>
            <span class="icon">✉️</span>
            Email
          </dt>
          <dd>{{ props.user_data.email || '—' }}</dd>
        </div>
      </dl>

      <button v-if="!isEditing" class="edit-btn" @click="EditUserInfo">Chỉnh sửa thông tin</button>
    </div>
  <EditUserProfile
    v-model="isEditing"
    :-user-data="props.user_data"
    :-on-save="UpdateUserData"
  />

  <OrderList
  :orders="MyOrder"
  :products="props.products"/>

  </div>
</template>



<style scoped>
.profile {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;

  font-family: 'Inter', sans-serif;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 18px;
  padding: 24px;
  width: 60%;

}

.card-head {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 20px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--line);
}

.avatar {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: var(--amber-soft);
  color: var(--amber);
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 20px;
  flex-shrink: 0;
}

.head-text h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 18px;
  color: var(--ink);
  margin-bottom: 4px;
}

.status {
  font-size: 12px;
  color: var(--muted);
}
.status.verified {
  color: var(--sage);
  font-weight: 600;
}

.info-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  margin: 0;
}

.info-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}

.info-row dt {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--muted);
  flex-shrink: 0;
}

.info-row dd {
  font-size: 14px;
  color: var(--ink);
  font-weight: 500;
  text-align: right;
  word-break: break-word;
}

.icon {
  font-size: 14px;
}

.edit-btn {
  width: 100%;
  margin-top: 22px;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: none;
  color: var(--ink);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background .15s ease, border-color .15s ease;
}
.edit-btn:hover {
  background: var(--amber-soft);
  border-color: var(--amber);
}

/* Trạng thái tải / lỗi */
.state {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 18px;
  padding: 24px;
}

.skeleton {
  background: linear-gradient(90deg, var(--line) 0%, #EFEAE0 50%, var(--line) 100%);
  background-size: 200% 100%;
  animation: shimmer 1.4s infinite;
  border-radius: 8px;
}

.avatar-sk {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  margin-bottom: 18px;
}

.skeleton-lines {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.line-sk {
  height: 12px;
}

@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}

.error-state {
  text-align: center;
}

.error-icon {
  font-size: 28px;
  margin-bottom: 8px;
}

.error-title {
  font-family: 'Fraunces', serif;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink);
  margin-bottom: 4px;
}

.error-desc {
  font-size: 13px;
  color: var(--muted);
  margin-bottom: 16px;
}

.retry-btn {
  padding: 10px 20px;
  border: none;
  border-radius: 10px;
  background: var(--ink);
  color: var(--paper);
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
}
.retry-btn:hover { background: var(--amber); }

@media (prefers-reduced-motion: reduce) {
  .skeleton { animation: none; }
}
</style>