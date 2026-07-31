<template>
  <div class="cashier-layout">
    <header class="topbar">
      <div class="brand">
        <span class="brand-mark">🛍️</span>
        <span class="brand-name">Tiện Đây · Thu ngân</span>
      </div>

      <nav class="tabs">
        <RouterLink to="/cashier/create-order" class="tab" active-class="active">
          🧾 Tạo đơn hàng
        </RouterLink>
        <RouterLink to="/cashier/order-list" class="tab" active-class="active">
          📋 Danh sách đơn hàng
        </RouterLink>
      </nav>

      <div class="topbar-right">
        <div class="staff-info">
          <div class="avatar">{{ staffInitials }}</div>
          <span class="staff-name">{{ staffName }}</span>
        </div>
        <button class="logout-btn" @click="$emit('logout')" title="Đăng xuất">⎋</button>
      </div>
    </header>

    <main class="content">
      <slot />
    </main>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  staffName: {
    type: String,
    default: 'Nhân viên'
  }
})

defineEmits(['logout'])

const staffInitials = computed(() => {
  const parts = props.staffName.trim().split(' ').filter(Boolean)
  const first = parts[0]?.[0] || ''
  const last = parts.length > 1 ? parts[parts.length - 1][0] : ''
  return (first + last).toUpperCase()
})
</script>

<style scoped>
.cashier-layout {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;

  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--paper);
  font-family: 'Inter', sans-serif;
  color: var(--ink);
}

.topbar {
  height: 64px;
  flex-shrink: 0;
  background: var(--panel);
  border-bottom: 1px solid var(--line);
  display: flex;
  align-items: center;
  gap: 24px;
  padding: 0 22px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.brand-mark { font-size: 19px; }

.brand-name {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 15.5px;
  white-space: nowrap;
}

.tabs {
  display: flex;
  gap: 4px;
  flex: 1;
}

.tab {
  padding: 9px 16px;
  border-radius: 10px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--muted);
  text-decoration: none;
  cursor: pointer;
  transition: background .15s ease, color .15s ease;
  white-space: nowrap;
}
.tab:hover { background: var(--amber-soft); color: var(--ink); }
.tab.active { background: var(--ink); color: var(--paper); }

.topbar-right {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.staff-info {
  display: flex;
  align-items: center;
  gap: 8px;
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

.staff-name {
  font-size: 13.5px;
  font-weight: 600;
  white-space: nowrap;
}

.logout-btn {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: none;
  cursor: pointer;
  font-size: 14px;
}
.logout-btn:hover { background: var(--amber-soft); }

.content {
  flex: 1;
  min-height: 0;
  padding: 20px;
  overflow-y: auto;
}

@media (max-width: 760px) {
  .brand-name { display: none; }
  .staff-name { display: none; }
}
</style>
