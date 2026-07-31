<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="modelValue" class="overlay" @click.self="handleCancel">
        <div class="modal" role="dialog" aria-modal="true">
          <div class="modal-head">
            <h2>{{ isEdit ? 'Sửa sản phẩm' : 'Thêm sản phẩm mới' }}</h2>
            <button class="close-btn" @click="handleCancel">✕</button>
          </div>

          <form class="modal-body" @submit.prevent="handleSubmit(isEdit)">
            <label class="field field-full">
              <span>Tên sản phẩm <em>*</em></span>
              <input
                type="text"
                v-model.trim="form.ten_sp"
                placeholder="Ví dụ: Tai nghe không dây Aura"
                :class="{ invalid: errors.ten_sp }"
                @input="errors.ten_sp = ''"
              />
              <span v-if="errors.ten_sp" class="field-error">{{ errors.ten_sp }}</span>
            </label>

            <div class="field-grid">
              <label class="field field-full">
                <span>Giá bán (₫) <em>*</em></span>
                <input
                  type="number"
                  min="0"
                  v-model.number="form.gia_ban"
                  placeholder=""
                  :class="{ invalid: errors.gia_ban }"
                  @input="errors.gia_ban = ''"
                />
                <span v-if="errors.gia_ban" class="field-error">{{ errors.gia_ban }}</span>
              </label>
              <label class="field">
                <span>Đơn vị <em>*</em></span>
                <input
                type="text"
                v-model.trim="form.don_vi"
                placeholder="Ví dụ: Lon"
                :class="{ invalid: errors.don_vi }"
                @input="errors.don_vi = ''"
              />
                <span v-if="errors.don_vi" class="field-error">{{ errors.don_vi }}</span>
              </label>

              <label class="field">
                <span>Danh mục</span>
                <select v-model="form.danh_muc_id">
                  <option v-for="c in categories" :key="c.danh_muc_id" :value="c.danh_muc_id">{{ c.ten_danh_muc }}</option>
                </select>
              </label>

              <label class="field">
                <span>Trạng thái</span>
                <select v-model="form.trang_thai">
                  <option value="DangBan">Đang bán</option>
                  <option value="DangAn">Đang ẩn</option>
                </select>
              </label>
              <label class="field">
                <span>Cập nhật ảnh</span>
                <input type="file" ref="fileInput">
              </label>
              <label class="field field-full">
                <span>Mô tả</span>
                <textarea rows="3" v-model.trim="form.mo_ta" placeholder="Mô tả ngắn về sản phẩm..."></textarea>
              </label>
            </div>

            <p v-if="submitError" class="submit-error">{{ submitError }}</p>

            <div class="modal-actions">
              <button type="button" class="cancel-btn" @click="handleCancel" :disabled="saving">Hủy</button>
              <button type="submit" class="save-btn" :disabled="saving">
                {{ saving ? 'Đang lưu...' : (isEdit ? 'Lưu thay đổi' : 'Thêm sản phẩm') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { reactive, ref, computed, watch } from 'vue'
import { UpdateProduct,CreateProduct } from '../services/adminService'

const props = defineProps({
  // null/false = đóng modal. object (có id) = sửa. object rỗng {} = thêm mới.
  modelValue: {
    type: [Object, Boolean, null],
    default: null
  },
    categories: {
    type: Array
  },
  NoticeError:{type:Function,required:true},
  NoticeSuccess:{type:Function,required:true},
})

const emit = defineEmits(['update:modelValue', 'saved', 'cancel'])

const defaultForm = () => ({
  ten_sp: '', gia_ban: null, don_vi: '', danh_muc_id: null, trang_thai: 'DangBan',mo_ta:''
})

const form = reactive(defaultForm())
const errors = reactive({ ten_sp: '', gia_ban: '', don_vi: '' })
const saving = ref(false)
const submitError = ref('')
const fileInput = ref(null)

const isEdit = computed(() => !!(props.modelValue && props.modelValue.id))

watch(() => props.modelValue, (val) => {
  if (val && typeof val === 'object') {
    Object.assign(form, defaultForm(), val)
    errors.ten_sp = ''; errors.gia_ban = ''; errors.don_vi = ''
    submitError.value = ''
  }
}, { immediate: true })

function validate() {
  let valid = true
  if (!form.ten_sp.trim()) { errors.ten_sp = 'Vui lòng nhập tên sản phẩm.'; valid = false }
  if (form.gia_ban === null || form.gia_ban <= 0) { errors.gia_ban = 'Vui lòng nhập giá hợp lệ.'; valid = false }
  if (!form.don_vi.trim()) { errors.don_vi = 'Vui lòng nhập đơn vị tính.'; valid = false }
  return valid
}

async function handleSubmit(isEdit) {
  submitError.value = ''

  if (!validate()) return

  const status = isEdit ? "sua" : "them"

  const formData = new FormData()
  formData.append("image", fileInput.value.files[0])
  formData.append("ma_sp",props.modelValue.ma_sp ? props.modelValue.ma_sp : '')
  formData.append("ten_sp", form.ten_sp)
  formData.append("gia_ban" , form.gia_ban)
  formData.append("don_vi", form.don_vi)
  formData.append("danh_muc_id",form.danh_muc_id)
  formData.append("trang_thai",form.trang_thai)
  formData.append("mo_ta",form.mo_ta)

 if (status === "sua") {

    const UpdateRes = await UpdateProduct(formData)
    console.log(formData.get("ma_sp"))

    if (UpdateRes.status == 'success') {
      props.NoticeSuccess(UpdateRes.message)
    } else {
      props.NoticeError(UpdateRes.error)
    }
  } 

  if (status === "them") {

    const CreateRes = await CreateProduct(formData)

    if (CreateRes.status == 'success') {
      props.NoticeSuccess(CreateRes.message)
    } else {
      props.NoticeError(CreateRes.error)
    }
  }

 
}

function handleCancel() {
  if (saving.value) return
  emit('cancel')
  emit('update:modelValue', null)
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
  --amber: #C7702A; --amber-soft: #F0DCC9; --line: #E4DFD6; --muted: #8A8377;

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
  padding: 22px 24px;
  border-bottom: 1px solid var(--line);
  position: sticky; top: 0; background: var(--panel);
}
.modal-head h2 { font-family: 'Fraunces', serif; font-weight: 600; font-size: 18px; }

.close-btn {
  width: 30px; height: 30px; border-radius: 50%;
  border: 1px solid var(--line); background: none; cursor: pointer; font-size: 13px;
}
.close-btn:hover { background: var(--amber-soft); }

.modal-body { padding: 22px 24px 24px; display: flex; flex-direction: column; gap: 16px; }

.field { display: flex; flex-direction: column; gap: 6px; font-size: 13px; color: var(--muted); }
.field em { color: var(--amber); font-style: normal; }
.field-full { grid-column: 1 / -1; }

.field-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }

.field input, .field select, .field textarea {
  font-family: 'Inter', sans-serif;
  font-size: 14px; color: var(--ink);
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  outline: none;
  resize: none;
  transition: border-color .15s ease, background .15s ease;
}
.field input:focus, .field select:focus, .field textarea:focus { border-color: var(--amber); background: var(--panel); }
.field input.invalid { border-color: #C0504D; background: #FBEAEA; }

.field-error { font-size: 12px; color: #B33A3A; }

.submit-error {
  font-size: 13px; color: #B33A3A; background: #FBEAEA;
  border: 1px solid #E9C6C6; border-radius: 10px; padding: 10px 14px;
}

.modal-actions { display: flex; justify-content: flex-end; gap: 10px; }

.cancel-btn {
  padding: 11px 18px; border: 1px solid var(--line); border-radius: 10px;
  background: none; color: var(--ink); font-size: 14px; font-weight: 600; cursor: pointer;
}
.cancel-btn:hover:not(:disabled) { background: var(--paper); }

.save-btn {
  padding: 11px 20px; border: none; border-radius: 10px;
  background: var(--ink); color: var(--paper); font-size: 14px; font-weight: 600; cursor: pointer;
}
.save-btn:hover:not(:disabled) { background: var(--amber); }
.save-btn:disabled, .cancel-btn:disabled { opacity: .6; cursor: not-allowed; }

.fade-enter-active, .fade-leave-active { transition: opacity .2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

@media (max-width: 480px) {
  .field-grid { grid-template-columns: 1fr; }
}
</style>
