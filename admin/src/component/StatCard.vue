<template>
  <div class="stat-card">
    <div class="stat-icon" :style="{ background: iconBg, color: iconColor }">{{ icon }}</div>
    <div class="stat-body">
      <span class="stat-label">{{ label }}</span>
      <span class="stat-value">{{ value }}</span>
      <span v-if="change !== null" class="stat-change" :class="change >= 1 ? 'up' : 'down'">
        {{ change >= 1 ? '▲ tăng' : '▼ giảm' }} {{ Math.abs(change.toFixed(2))*100 }}% so với ngày hôm qua
      </span>
    </div>
  </div>
</template>

<script setup>
defineProps({
  icon: { type: String, default: '📦' },
  label: { type: String, required: true },
  value: { type: [String, Number], required: true },
  change: { type: Number, default: null },
  iconBg: { type: String, default: 'var(--amber-soft)' },
  iconColor: { type: String, default: 'var(--amber)' }
})
</script>

<style scoped>
.stat-card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 20px;
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.stat-icon {
  width: 44px;
  height: 44px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  flex-shrink: 0;
}

.stat-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.stat-label {
  font-size: 12.5px;
  color: var(--muted);
}

.stat-value {
  font-family: 'Fraunces', serif;
  font-weight: 700;
  font-size: 24px;
  color: var(--ink);
}

.stat-change {
  font-size: 11.5px;
  font-weight: 600;
}
.stat-change.up { color: var(--sage); }
.stat-change.down { color: #B33A3A; }
</style>
