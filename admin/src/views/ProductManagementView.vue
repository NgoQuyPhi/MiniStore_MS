<template>
  <div class="product-mgmt">
    <div class="toolbar">
      <div class="search-wrap">
        <span class="search-icon">🔍</span>
        <input type="text" v-model="searchTerm" placeholder="Tìm theo tên sản phẩm..." />
      </div>

      <select v-model="categoryFilter" class="filter-select">
        <option v-for="c in Cate" :key="c.danh_muc_id" :value="c.danh_muc_id">{{ c.ten_danh_muc }}</option>
      </select>

      <select v-model="statusFilter" class="filter-select">
        <option value="">Tất cả trạng thái</option>
        <option value="DangBan">Đang bán</option>
        <option value="DangAn">Đang ẩn</option>
      </select>

      <button class="add-btn" @click="openAddModal">+ Thêm sản phẩm</button>
    </div>

    <div class="table-card">
      <table v-if="filteredProducts.length">
        <thead>
          <tr>
            <th class="col-product">Sản phẩm</th>
            <th>Danh mục</th>
            <th>Giá</th>
            <th>Đơn vị</th>
            <th>Trạng thái</th>
            <th class="col-actions">Thao tác</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in filteredProducts" :key="p.id">
            <td class="col-product">
              <div class="product-cell">
                <span class="p-emoji">{{ p.emoji || '📦' }}</span>
                <span class="p-name">{{ p.ten_sp }}</span>
              </div>
            </td>
            <td>{{ p.ten_danh_muc || '—' }}</td>
            <td class="mono">{{ formatPrice(p.gia_ban) }}</td>
            <td>{{ p.don_vi }}</td>
            <td>
              <span class="status" :class="p.trang_thai">{{ p.trang_thai === 'DangBan' ? 'Đang bán' : 'Đang ẩn' }}</span>
            </td>
            <td class="col-actions">
              <button class="row-btn" @click="openEditModal(p)" title="Sửa">✏️</button>
              <button class="row-btn danger" @click="askDelete(p)" title="Xóa">🗑️</button>
            </td>
          </tr>
        </tbody>
      </table>

      <div v-else class="empty">
        <div class="icon">🏷️</div>
        <div class="title">Không tìm thấy sản phẩm nào</div>
        <div class="desc">Thử đổi từ khóa tìm kiếm hoặc bộ lọc.</div>
      </div>
    </div>

    <ProductFormModal
      v-model="editingProduct"
      :-notice-error="props.NoticeError"
      :-notice-success="props.NoticeSuccess"
      :categories="Cate"

    />

    <!-- Modal xác nhận xóa -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="deletingProduct" class="overlay" @click.self="deletingProduct = null">
          <div class="confirm-modal">
            <div class="confirm-icon">⚠️</div>
            <h3>Xóa sản phẩm này?</h3>
            <p>"{{ deletingProduct.ten_sp }}" sẽ bị xóa vĩnh viễn khỏi cửa hàng.</p>
            <div class="confirm-actions">
              <button class="keep-btn" @click="deletingProduct = null" :disabled="deleting">Hủy</button>
              <button class="delete-btn" @click="confirmDelete" :disabled="deleting">
                {{ deleting ? 'Đang xóa...' : 'Xóa sản phẩm' }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { GetAllProduct,DeleteProducts } from '../services/adminService.js'
import ProductFormModal from '../component/ProductFormModal.vue'
import { useRouter } from 'vue-router'



const router = useRouter()
const products = ref([])
const Cate = ref([])

onMounted(async () => {
  const data = await GetAllProduct()

  if(data.status === 'success') {
    props.NoticeSuccess(data.message)
    products.value = data.product
    Cate.value = data.cate
  } else {
    props.NoticeError(data.error)
  }
})

const props = defineProps({
  NoticeError:{type:Function,required:true},
  NoticeSuccess:{type:Function,required:true},
})

const emit = defineEmits(['product-saved', 'product-deleted'])

const searchTerm = ref('')
const categoryFilter = ref('')
const statusFilter = ref('')
const editingProduct = ref(null)
const deletingProduct = ref(null)
const deleting = ref(false)

const filteredProducts = computed(() => {
  return products.value.filter(p => {
    const matchSearch = !searchTerm.value || p.ten_sp.toLowerCase().includes(searchTerm.value.toLowerCase())
    const matchCategory = !categoryFilter.value || p.danh_muc_id === categoryFilter.value
    const matchStatus = !statusFilter.value || p.trang_thai === statusFilter.value
    return matchSearch && matchCategory && matchStatus
  })
})

function openAddModal() {
  editingProduct.value = {}
}
function openEditModal(product) {
  editingProduct.value = { ...product }
}
function handleSaved(payload) {
  emit('product-saved', payload)
}

function askDelete(product) {
  deletingProduct.value = product
}

async function confirmDelete() {
  console.log(typeof(deletingProduct.value.id))
  const deleteres = await DeleteProducts(deletingProduct.value.id)

  if (deleteres.status === "failed") {
    props.NoticeError(deleteres.error)
  } else {
    props.NoticeSuccess(deleteres.message)
    router.go(0)
    deletingProduct.value = null
  }
}

function formatPrice(v) {
  return (v || 0).toLocaleString('vi-VN') + '₫'
}
</script>

<style scoped>
.product-mgmt {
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
  min-width: 200px;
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
  width: 90%;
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

.add-btn {
  padding: 10px 18px;
  border: none;
  border-radius: 10px;
  background: var(--ink);
  color: var(--paper);
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  transition: background .15s ease;
}
.add-btn:hover { background: var(--amber); }

.table-card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  overflow: hidden;
}

table {
  width: 100%;
  border-collapse: collapse;
}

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
}
tbody tr:last-child td { border-bottom: none; }
tbody tr:hover { background: #FBFAF7; }

.col-product { min-width: 220px; }

.product-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.p-emoji { font-size: 18px; }

.p-name { font-weight: 500; }

.mono { font-variant-numeric: tabular-nums; }

.stock.low { color: #B33A3A; font-weight: 700; }

.status {
  font-size: 11.5px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 999px;
  white-space: nowrap;
}
.status.active { background: #DEEBD8; color: var(--sage); }
.status.hidden { background: #EEE9E2; color: var(--muted); }

.col-actions {
  text-align: right;
  white-space: nowrap;
}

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

/* Modal xác nhận xóa */
.overlay {
  position: fixed; inset: 0;
  background: rgba(28, 27, 26, 0.55);
  backdrop-filter: blur(2px);
  display: flex; align-items: center; justify-content: center;
  padding: 20px; z-index: 2000;
}

.confirm-modal {
  background: var(--panel);
  border-radius: 18px;
  padding: 26px;
  width: 100%;
  max-width: 340px;
  text-align: center;
  box-shadow: 0 30px 70px -20px rgba(28, 27, 26, 0.4);
}
.confirm-icon { font-size: 28px; margin-bottom: 8px; }
.confirm-modal h3 { font-family: 'Fraunces', serif; font-weight: 600; font-size: 17px; margin-bottom: 8px; }
.confirm-modal p { font-size: 13px; color: var(--muted); line-height: 1.5; margin-bottom: 20px; }

.confirm-actions { display: flex; flex-direction: column; gap: 8px; }

.keep-btn {
  padding: 12px; border-radius: 10px; border: 1px solid var(--line);
  background: none; color: var(--ink); font-size: 14px; font-weight: 600; cursor: pointer;
}
.keep-btn:hover:not(:disabled) { background: var(--paper); }

.delete-btn {
  padding: 12px; border-radius: 10px; border: none;
  background: #B33A3A; color: #fff; font-size: 14px; font-weight: 600; cursor: pointer;
}
.delete-btn:hover:not(:disabled) { background: #962F2F; }
.delete-btn:disabled, .keep-btn:disabled { opacity: .6; cursor: not-allowed; }

.fade-enter-active, .fade-leave-active { transition: opacity .2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

@media (max-width: 700px) {
  .table-card { overflow-x: auto; }
  table { min-width: 600px; }
}
</style>
