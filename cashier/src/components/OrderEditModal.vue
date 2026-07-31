<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="modelValue" class="overlay" @click.self="handleCancel">
        <div class="modal" role="dialog" aria-modal="true">
          <div class="modal-head">
            <h2>Sửa đơn hàng #{{ modelValue.code }}</h2>
            <button class="close-btn" @click="handleCancel">✕</button>
          </div>

          <div class="modal-body">
            <!-- Thông tin khách hàng -->
            <div class="field-grid">
              <label class="field">
                <span>Tên khách hàng</span>
                <input type="text" v-model.trim="form.customerName" placeholder="Khách lẻ" />
              </label>
              <label class="field">
                <span>Số điện thoại</span>
                <input type="tel" v-model.trim="form.customerPhone" placeholder="09xx xxx xxx" />
              </label>
            </div>

            <!-- Danh sách sản phẩm có thể chỉnh số lượng / xóa -->
            <div class="items-section">
              <div class="items-head">
                <h3>Sản phẩm</h3>
                <button class="add-item-btn" @click="showAddItem = !showAddItem">+ Thêm sản phẩm</button>
              </div>

              <!-- Thêm sản phẩm mới vào đơn -->
              <div v-if="showAddItem" class="add-item-row">
                <select v-model="selectedProductId" class="add-item-select">
                  <option value="">Chọn sản phẩm để thêm...</option>
                  <option v-for="p in availableProducts" :key="p.id" :value="p.id">
                    {{ p.name }} — {{ formatPrice(p.price) }}
                  </option>
                </select>
                <button class="confirm-add-btn" :disabled="!selectedProductId" @click="handleAddItem">Thêm</button>
              </div>

              <div class="items-list">
                <div class="item-row" v-for="item in form.items" :key="item.id">
                  <span class="item-emoji">{{ item.emoji || '📦' }}</span>
                  <span class="item-name">{{ item.name }}</span>
                  <div class="qty">
                    <button @click="decreaseQty(item)">−</button>
                    <span>{{ item.qty }}</span>
                    <button @click="increaseQty(item)">+</button>
                  </div>
                  <span class="item-total">{{ formatPrice(item.price * item.qty) }}</span>
                  <button class="remove-btn" @click="removeItem(item)">✕</button>
                </div>

                <div v-if="!form.items.length" class="items-empty">
                  Đơn hàng không còn sản phẩm nào. Thêm ít nhất 1 sản phẩm để lưu.
                </div>
              </div>
            </div>

            <!-- Tổng tiền -->
            <div class="totals">
              <div class="row total"><span>Tổng cộng</span><span>{{ formatPrice(newTotal) }}</span></div>
              <div class="row-note" v-if="newTotal !== originalTotal">
                Thay đổi so với đơn gốc: <strong :class="newTotal > originalTotal ? 'up' : 'down'">
                  {{ newTotal > originalTotal ? '+' : '' }}{{ formatPrice(newTotal - originalTotal) }}
                </strong>
              </div>
            </div>

            <p v-if="submitError" class="submit-error">{{ submitError }}</p>

            <div class="modal-actions">
              <button class="cancel-btn" @click="handleCancel" :disabled="saving">Hủy</button>
              <button class="save-btn" :disabled="saving || !form.items.length" @click="handleSave">
                {{ saving ? 'Đang lưu...' : 'Lưu thay đổi' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { reactive, ref, computed, watch } from 'vue'

const props = defineProps({
  // null = đóng modal. object đơn hàng = mở modal sửa đơn đó.
  modelValue: {
    type: [Object, null],
    default: null
  },
  // Danh sách sản phẩm còn bán, dùng để thêm vào đơn khi sửa
  products: {
    type: Array,
    default: () => ([
      { id: 1, name: 'Tai nghe không dây Aura', price: 890000, emoji: '🎧' },
      { id: 2, name: 'Bàn phím cơ Compact 68', price: 1250000, emoji: '⌨️' },
      { id: 4, name: 'Đèn bàn LED Studio', price: 620000, emoji: '💡' },
    ])
  },
  // Hàm gọi API lưu thay đổi thật, nhận (orderId, payload)
  onSaveOrder: {
    type: Function,
    default: null
  }
})

const emit = defineEmits(['update:modelValue', 'saved', 'cancel'])

const form = reactive({ customerName: '', customerPhone: '', items: [] })
const originalTotal = ref(0)
const showAddItem = ref(false)
const selectedProductId = ref('')
const saving = ref(false)
const submitError = ref('')

watch(() => props.modelValue, (order) => {
  if (order) {
    form.customerName = order.customerName || ''
    form.customerPhone = order.customerPhone || ''
    form.items = (order.items || []).map(i => ({ ...i }))
    originalTotal.value = order.total ?? form.items.reduce((s, i) => s + i.price * i.qty, 0)
    showAddItem.value = false
    selectedProductId.value = ''
    submitError.value = ''
  }
}, { immediate: true })

const availableProducts = computed(() => {
  const idsInCart = new Set(form.items.map(i => i.id))
  return props.products.filter(p => !idsInCart.has(p.id))
})

const newTotal = computed(() => form.items.reduce((s, i) => s + i.price * i.qty, 0))

function increaseQty(item) { item.qty++ }
function decreaseQty(item) {
  if (item.qty > 1) item.qty--
  else removeItem(item)
}
function removeItem(item) {
  form.items = form.items.filter(i => i.id !== item.id)
}

function handleAddItem() {
  const product = props.products.find(p => p.id === selectedProductId.value)
  if (!product) return
  form.items.push({ ...product, qty: 1 })
  selectedProductId.value = ''
  showAddItem.value = false
}

async function handleSave() {
  submitError.value = ''
  const payload = {
    customerName: form.customerName,
    customerPhone: form.customerPhone,
    items: form.items,
    total: newTotal.value
  }

  if (!props.onSaveOrder) {
    emit('saved', { ...props.modelValue, ...payload })
    emit('update:modelValue', null)
    return
  }

  saving.value = true
  try {
    await props.onSaveOrder(props.modelValue.id, payload)
    emit('saved', { ...props.modelValue, ...payload })
    emit('update:modelValue', null)
  } catch (e) {
    submitError.value = e?.message || 'Không thể lưu thay đổi, vui lòng thử lại.'
  } finally {
    saving.value = false
  }
}

function handleCancel() {
  if (saving.value) return
  emit('cancel')
  emit('update:modelValue', null)
}

function formatPrice(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
}
</script>

<style scoped>
.overlay {
  position: fixed; inset: 0;
  background: rgba(28, 27, 26, 0.55);
  backdrop-filter: blur(2px);
  display: flex; align-items: center; justify-content: center;
  padding: 20px; z-index: 2000;
}

.modal {
  --ink: #1C1B1A; --paper: #F6F3EE; --panel: #FFFFFF;
  --amber: #C7702A; --amber-soft: #F0DCC9; --sage: #6B7F5B; --line: #E4DFD6; --muted: #8A8377;

  font-family: 'Inter', sans-serif;
  background: var(--panel);
  border-radius: 20px;
  width: 100%;
  max-width: 480px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 30px 70px -20px rgba(28, 27, 26, 0.4);
}

.modal-head {
  display: flex; align-items: center; justify-content: space-between;
  padding: 20px 22px;
  border-bottom: 1px solid var(--line);
  position: sticky; top: 0; background: var(--panel);
}
.modal-head h2 { font-family: 'Fraunces', serif; font-weight: 600; font-size: 17px; }

.close-btn {
  width: 30px; height: 30px; border-radius: 50%;
  border: 1px solid var(--line); background: none; cursor: pointer; font-size: 13px;
}
.close-btn:hover { background: var(--amber-soft); }

.modal-body { padding: 20px 22px 22px; display: flex; flex-direction: column; gap: 18px; }

.field-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.field { display: flex; flex-direction: column; gap: 5px; font-size: 12.5px; color: var(--muted); }
.field input {
  padding: 9px 11px; border: 1px solid var(--line); border-radius: 10px;
  background: var(--paper); font-size: 13.5px; outline: none;
}
.field input:focus { border-color: var(--amber); }

.items-section { display: flex; flex-direction: column; gap: 10px; }
.items-head { display: flex; align-items: center; justify-content: space-between; }
.items-head h3 { font-size: 14px; font-weight: 600; }

.add-item-btn {
  background: none; border: none; color: var(--amber);
  font-size: 12.5px; font-weight: 600; cursor: pointer;
}

.add-item-row { display: flex; gap: 8px; }
.add-item-select {
  flex: 1; padding: 9px 10px; border: 1px solid var(--line); border-radius: 10px;
  background: var(--paper); font-size: 13px; outline: none; cursor: pointer;
}
.confirm-add-btn {
  padding: 9px 14px; border: none; border-radius: 10px;
  background: var(--ink); color: var(--paper); font-size: 12.5px; font-weight: 600; cursor: pointer;
}
.confirm-add-btn:disabled { opacity: .5; cursor: not-allowed; }

.items-list { display: flex; flex-direction: column; gap: 10px; }
.item-row { display: flex; align-items: center; gap: 8px; }
.item-emoji { font-size: 16px; flex-shrink: 0; }
.item-name { flex: 1; min-width: 0; font-size: 13px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

.qty { display: flex; align-items: center; border: 1px solid var(--line); border-radius: 999px; flex-shrink: 0; }
.qty button { width: 22px; height: 22px; border: none; background: none; cursor: pointer; font-size: 13px; }
.qty button:hover { background: var(--amber-soft); }
.qty span { min-width: 18px; text-align: center; font-size: 12px; }

.item-total { font-size: 13px; font-weight: 600; min-width: 80px; text-align: right; flex-shrink: 0; }

.remove-btn { background: none; border: none; color: var(--muted); cursor: pointer; font-size: 12px; flex-shrink: 0; }
.remove-btn:hover { color: #B33A3A; }

.items-empty { font-size: 12.5px; color: var(--muted); text-align: center; padding: 10px 0; }

.totals { border-top: 1px solid var(--line); padding-top: 12px; }
.row.total { display: flex; justify-content: space-between; font-size: 16px; font-weight: 700; }
.row-note { font-size: 12px; color: var(--muted); margin-top: 4px; }
.row-note strong.up { color: #B33A3A; }
.row-note strong.down { color: var(--sage); }

.submit-error {
  font-size: 12.5px; color: #B33A3A; background: #FBEAEA;
  border: 1px solid #E9C6C6; border-radius: 10px; padding: 9px 12px;
}

.modal-actions { display: flex; justify-content: flex-end; gap: 10px; }
.cancel-btn {
  padding: 10px 16px; border: 1px solid var(--line); border-radius: 10px;
  background: none; font-size: 13.5px; font-weight: 600; cursor: pointer;
}
.cancel-btn:hover:not(:disabled) { background: var(--paper); }
.save-btn {
  padding: 10px 18px; border: none; border-radius: 10px;
  background: var(--ink); color: var(--paper); font-size: 13.5px; font-weight: 600; cursor: pointer;
}
.save-btn:hover:not(:disabled) { background: var(--amber); }
.save-btn:disabled, .cancel-btn:disabled { opacity: .6; cursor: not-allowed; }

.fade-enter-active, .fade-leave-active { transition: opacity .2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

@media (max-width: 480px) {
  .field-grid { grid-template-columns: 1fr; }
}
</style>
