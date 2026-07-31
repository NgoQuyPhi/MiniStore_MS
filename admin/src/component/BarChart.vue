<template>
  <div class="bar-chart">
    <svg :viewBox="`0 0 ${width} ${height}`" preserveAspectRatio="none" class="chart-svg">
      <!-- Đường lưới ngang -->
      <line
        v-for="i in 4"
        :key="'grid'+i"
        :x1="padding.left"
        :x2="width - padding.right"
        :y1="gridY(i)"
        :y2="gridY(i)"
        class="grid-line"
      />

      <!-- Các cột -->
      <g v-for="(d, i) in data" :key="d.label">
        <rect
          :x="barX(i)"
          :y="barY(d.value)"
          :width="barWidth"
          :height="barHeight(d.value)"
          rx="4"
          class="bar"
          :class="{ highlighted: i === data.length - 1 }"
        />
        <text
          :x="barX(i) + barWidth / 2"
          :y="barY(d.value) - 4"
          text-anchor="middle"
          class="bar-value"
        >
  {{ d.value }}
</text>
      </g>
    </svg>

    <div class="labels">
      <span v-for="d in data" :key="d.label" class="label">{{ d.label }}</span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  data: {
    type: Array,
    required: true
    // [{ label: 'T2', value: 1200000 }, ...]
  },
  height: {
    type: Number,
    default: 220
  }
})

const width = 560
const padding = { top: 10, right: 10, bottom: 10, left: 10 }
const barGap = 14

const maxValue = computed(() => Math.max(...props.data.map(d => d.value), 1))

const chartWidth = computed(() => width - padding.left - padding.right)
const barWidth = computed(() => (chartWidth.value - barGap * (props.data.length - 1)) / props.data.length)

function barX(i) {
  return padding.left + i * (barWidth.value + barGap)
}

function barHeight(value) {
  const usable = props.height - padding.top - padding.bottom
  return (value / maxValue.value) * usable * 0.9
}

function barY(value) {
  return props.height - padding.bottom - barHeight(value)
}

function gridY(i) {
  const usable = props.height - padding.top - padding.bottom
  return padding.top + (usable / 4) * i
}
</script>

<style scoped>
.bar-chart {
  width: 100%;
}

.chart-svg {
  width: 100%;
  display: block;
}

.grid-line {
  stroke: var(--line);
  stroke-width: 1;
  stroke-dasharray: 3 4;
}

.bar {
  fill: var(--amber-soft);
  transition: fill .15s ease;
}

.bar.highlighted {
  fill: var(--amber);
}

.labels {
  display: flex;
  justify-content: space-between;
  padding: 6px 10px 0;
}

.label {
  font-size: 11.5px;
  color: var(--muted);
  flex: 1;
  text-align: center;
}
.bar-value {
  font-size: 11px;
  fill: var(--muted); /* hoặc màu bạn muốn */
}
</style>
