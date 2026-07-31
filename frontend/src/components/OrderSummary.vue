<template>
  <aside class="receipt">
    <div class="receipt-head">
      <h2>Đơn hàng của bạn</h2>
      <span class="count">{{ items.length }} sản phẩm</span>
    </div>

    <div class="receipt-list">
      <div class="line-item" v-for="item in items" :key="item.id">
        <span class="qty">{{ item.so_luong }}×</span>
        <span class="name">{{ item.ten_sp }}</span>
        <span class="amount">{{formatPrice(item.gia_ban * item.so_luong)}}</span>
      </div>
    </div>

    <div class="perforation"></div>

    <div class="receipt-totals">
      <div class="row">
        <span>Tạm tính</span>
        <span>{{formatPrice(props.subtotal)}}</span>
      </div>
      <div class="row">
        <span>Phí vận chuyển</span>
        <span>{{ props.shipping === 0 ? 'Miễn phí' : formatPrice(props.shipping)}}</span>
      </div>
      <div class="row" v-if="discount > 0">
        <span>Giảm giá</span>
        <span class="discount">−{{ formatPrice(discount) }}</span>
      </div>
      <div class="row total">
        <span>Tổng cộng</span>
        <span>{{formatPrice(total)}}</span>
      </div>
    </div>

    <button class="pay-btn" :disabled="disabled" @click="$emit('submit')">
      {{ disabled ? 'Đang xử lý...' : `Đặt hàng · ${formatPrice(total)}` }}
    </button>

    <p class="fineprint">Bằng việc đặt hàng, bạn đồng ý với điều khoản mua hàng của chúng tôi.</p>
  </aside>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  items: {
    type: Array,
    default: () => []
  },
  shipping: {
    type: Number,
    default: 0
  },
  subtotal: {
    type: Number,
    default: 0
  },
  discount: {
    type: Number,
    default: 0
  },
  disabled: {
    type: Boolean,
    default: false
  }
})

defineEmits(['submit'])


const total = computed(() => props.subtotal + props.shipping - props.discount)

function formatPrice(v) {
  return v.toLocaleString('vi-VN') + '₫'
}
</script>

<style scoped>
.receipt {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 24px;
  position: sticky;
  top: 24px;
}

.receipt-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 16px;
}

.receipt-head h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 18px;
  color: var(--ink);
}

.count {
  font-size: 12.5px;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}

.receipt-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 240px;
  overflow-y: auto;
  padding-right: 4px;
}
.receipt-list::-webkit-scrollbar { width: 5px; }
.receipt-list::-webkit-scrollbar-thumb { background: var(--line); border-radius: 10px; }

.line-item {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-family: 'IBM Plex Mono', monospace;
  font-size: 13px;
  color: var(--ink);
}

.line-item .qty {
  color: var(--muted);
  flex-shrink: 0;
}

.line-item .name {
  flex: 1;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--muted);
}

.line-item .amount {
  flex-shrink: 0;
  font-variant-numeric: tabular-nums;
}

/* Đường răng cưa kiểu hóa đơn giấy — chi tiết nhận diện của khu vực tóm tắt */
.perforation {
  height: 12px;
  margin: 18px 0;
  background-image: radial-gradient(circle at 6px 6px, transparent 5px, var(--paper) 5.5px);
  background-size: 12px 12px;
  background-repeat: repeat-x;
  background-position: center;
  border-top: 1px dashed var(--line);
  border-bottom: 1px dashed var(--line);
}

.receipt-totals {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.row {
  display: flex;
  justify-content: space-between;
  font-size: 14px;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}

.row .discount { color: var(--sage); }

.row.total {
  color: var(--ink);
  font-weight: 700;
  font-size: 18px;
  margin-top: 6px;
  padding-top: 12px;
  border-top: 1px solid var(--line);
}

.pay-btn {
  width: 100%;
  margin-top: 20px;
  padding: 15px;
  border: none;
  border-radius: 12px;
  background: var(--ink);
  color: var(--paper);
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: transform .15s ease, background .15s ease;
}
.pay-btn:hover { background: var(--amber); }
.pay-btn:active { transform: scale(0.98); }
.pay-btn:disabled {
  background: var(--line);
  color: var(--muted);
  cursor: not-allowed;
}

.fineprint {
  margin-top: 12px;
  font-size: 11.5px;
  color: var(--muted);
  text-align: center;
  line-height: 1.4;
}

@media (max-width: 900px) {
  .receipt { position: static; }
}
</style>
