<template>
  <div class="admin-layout">
    <aside class="sidebar" :class="{ collapsed }">
      <div class="sidebar-head">
        <div class="brand" v-if="!collapsed">
          <span class="brand-mark">🛍️</span>
          <span class="brand-name">Tiện Đây</span>
        </div>
        <span class="brand-mark" v-else>🛍️</span>
        <button class="collapse-btn" @click="collapsed = !collapsed">
          {{ collapsed ? '»' : '«' }}
        </button>
      </div>

      <nav class="nav">
        <RouterLink
          v-for="item in navItems"
          :key="item.key"
          class="nav-item"
          :to="item.to"
          active-class="active"
        >
          <span class="nav-icon">{{ item.icon }}</span>
          <span class="nav-label" v-if="!collapsed">{{ item.label }}</span>
        </RouterLink>
      </nav>

      <div class="sidebar-foot">
        <div class="admin-info">
          <div class="avatar">{{ adminInitials }}</div>
          <div class="admin-text" v-if="!collapsed">
            <span class="name">{{ props.adminName }}</span>
            <span class="role">Quản trị viên</span>
          </div>
        </div>
      </div>
    </aside>

    <div class="main">
      <header class="topbar">
        <h1 class="page-title">{{ pageTitle }}</h1>
        <div class="topbar-right">
          <button class="icon-btn" title="Đăng xuất" @click="Logout">⎋</button>
        </div>
      </header>

      <main class="content">
        <slot />
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'

const props = defineProps({

  adminName: {
    type:String,
    default: '__'
  },
  NoticeSuccess:{type:Function, required:true}
})


const emit = defineEmits(['logout'])

const route = useRoute()
const collapsed = ref(false)

const navItems = [
  { key: 'dashboard', icon: '📊', label: 'Tổng quan', to: '/admin/dashboard' },
  { key: 'products', icon: '🏷️', label: 'Sản phẩm', to: '/admin/products' },
  { key: 'orders', icon: '🧾', label: 'Đơn hàng', to: '/admin/orders' },
  { key: 'customers', icon: '👥', label: 'Khách hàng', to: '/admin/customers' },
  { key: 'revenue', icon: '⚙️', label: 'Báo cáo doanh thu', to: '/admin/revenue' },
]

// Lấy tiêu đề trang từ route.meta.title (khai báo sẵn trong router), có fallback nếu quên khai báo
const pageTitle = computed(() => route.meta?.title || 'Quản trị')

const adminInitials = computed(() => {
  const parts = props.adminName.trim().split(' ').filter(Boolean)
  const first = parts[0]?.[0] || ''
  const last = parts.length > 1 ? parts[parts.length - 1][0] : ''
  return (first + last).toUpperCase()
})
function Logout() {
    emit('logout')
}
</script>

<style scoped>
.admin-layout {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;
  --sidebar-bg: #201F1D;

  font-family: 'Inter', sans-serif;
  color: var(--ink);
  display: flex;
  min-height: 100vh;
  background: var(--paper);
}

/* Sidebar */
.sidebar {
  width: 230px;
  background: var(--sidebar-bg);
  color: #EDE9E2;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
  transition: width .2s ease;
}
.sidebar.collapsed { width: 72px; }

.sidebar-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 18px;
  border-bottom: 1px solid rgba(255,255,255,0.08);
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
}

.brand-mark { font-size: 20px; }

.brand-name {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 16px;
  white-space: nowrap;
}

.collapse-btn {
  background: none;
  border: none;
  color: #B7AF9F;
  cursor: pointer;
  font-size: 13px;
  padding: 4px;
}
.collapse-btn:hover { color: #fff; }

.nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 14px 10px;
  flex: 1;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 11px 12px;
  border-radius: 10px;
  color: #C9C2B5;
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: background .15s ease, color .15s ease;
  white-space: nowrap;
  overflow: hidden;
}
.nav-item:hover { background: rgba(255,255,255,0.06); color: #fff; }
.nav-item.active { background: var(--amber); color: #fff; }

.nav-icon { font-size: 16px; flex-shrink: 0; width: 18px; text-align: center; }

.sidebar-foot {
  padding: 16px 14px;
  border-top: 1px solid rgba(255,255,255,0.08);
}

.admin-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: var(--amber-soft);
  color: var(--amber);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 13px;
  flex-shrink: 0;
}

.admin-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.admin-text .name {
  font-size: 13.5px;
  font-weight: 600;
  color: #fff;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.admin-text .role {
  font-size: 11.5px;
  color: #A9A196;
}

/* Main */
.main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.topbar {
  height: 68px;
  flex-shrink: 0;
  background: var(--panel);
  border-bottom: 1px solid var(--line);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 28px;
}

.page-title {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 19px;
}

.topbar-right {
  display: flex;
  gap: 8px;
}

.icon-btn {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: none;
  cursor: pointer;
  font-size: 15px;
  transition: background .15s ease;
}
.icon-btn:hover { background: var(--amber-soft); }

.content {
  flex: 1;
  padding: 28px;
  overflow-y: auto;
}

@media (max-width: 860px) {
  .sidebar { position: fixed; z-index: 100; height: 100%; }
  .sidebar:not(.collapsed) { width: 230px; }
}
</style>