<script setup>
import { ref, computed, onMounted } from 'vue'
import PaymentMethod from '../components/PaymentMethod.vue'
import OrderSummary from '../components/OrderSummary.vue'
import ShippingForm from '../components/ShippingForm.vue'
import { checkDiscountCode } from '../services/discountService.js'
import DiscountCode from '../components/DiscountCode.vue'

import { GetCart,ClearCart } from '../services/cartService.js'
import { CreateOrder } from '../services/orderService.js'
import AppHeaderCom from '../components/AppHeaderCom.vue'
import { useRouter } from 'vue-router'

const DataRes = ref([])

const items = ref([])
const paymentMethod = ref('TienMat')
const isSubmitting = ref(false)
const formError = ref('')
const subtotal = computed(() => items.value.reduce((s, i) => s + i.gia_ban * i.so_luong, 0))
const shippingFee = computed(() => (subtotal.value === 0 || subtotal.value >= 1000000 ? 0 : 30000))
const orderTotal = computed(() => subtotal.value + shippingFee.value - discount.value)

const route = useRouter()



const props = defineProps({
  products:{type:Array,required:true},
  isauth:{type :Boolean, required:true},
  session_id:{type:String, default: ''},
  user_data:{type:Object},
  popsuccess:{type:Function},
  poperror:{type:Function},
  changepass:{type:Function, default : null},
})

const shippingInfo = ref({
  fullName: props.user_data.ho_ten,
  phone: props.user_data.so_dien_thoai,
  address: '',
  city: '',
  note: ''
})

const OrderInfo = ref({
  phuong_thuc_thanh_toan:paymentMethod.value,
  ma_giam_gia:'',
  dia_chi: '',
  ghi_chu: ''
})
const discount = ref(0)
// Danh sách mã BIN ngân hàng: https://api.vietqr.io/v2/banks
const STORE_BANK = {
  bin: '970422',            // mã BIN ngân hàng, ví dụ 970436 = Vietcombank
  accountNo: '229118889',  // số tài khoản nhận tiền
  accountName: 'NGO QUY PHI' // tên chủ tài khoản, KHÔNG dấu
}

// Nội dung chuyển khoản: nên có mã đơn hàng để dễ đối soát,
// VietQR yêu cầu không dấu và không ký tự đặc biệt
const transferNote = computed(() => `DH${Date.now().toString().slice(-8)}`)

// Build URL ảnh QR động theo VietQR Quick Link (không cần API key)
// Cấu trúc: img.vietqr.io/image/<BIN>-<SoTaiKhoan>-<template>.png?amount=...&addInfo=...&accountName=...
const qrImageUrl = computed(() => {
  const base = `https://img.vietqr.io/image/${STORE_BANK.bin}-${STORE_BANK.accountNo}-compact2.png`
  const params = new URLSearchParams({
    amount: orderTotal.value,
    addInfo: transferNote.value,
    accountName: STORE_BANK.accountName
  })
  return `${base}?${params.toString()}`
})

const bankInfo = computed(() => ({
  bankName: 'Vietcombank',
  accountNumber: STORE_BANK.accountNo,
  accountName: STORE_BANK.accountName,
  amount: orderTotal.value
}))



const isShippingValid = computed(() => {
  const s = shippingInfo.value
  return s.fullName.trim() && s.phone.trim() && s.address.trim() && s.city.trim()
})


onMounted(async () => {
  if (!props.session_id || !props.isauth) {
    return
  }
  const Data = await GetCart(props.session_id)
  items.value = mergeProductsAndCart(props.products,Data.cartData)
})

function mergeProductsAndCart(products, cartData) {
  // Tạo Map để tra cứu nhanh số lượng và giá bán theo ma_sp
  const cartMap = new Map(
    cartData.map(item => [item.ma_sp, { so_luong: item.so_luong, gia_ban: item.gia_ban }])
  );

  // Lọc và merge dữ liệu
  return products
    .filter(p => cartMap.has(p.ma_sp))
    .map(p => ({
      ...p,
      ...cartMap.get(p.ma_sp) // thêm so_luong và gia_ban từ backend
    }));
}

function handleDiscountApplied(applied) {
  discount.value = applied.amount
  OrderInfo.value.ma_giam_gia = applied.code

}

function handleDiscountRemoved() {
  discount.value = 0
  OrderInfo.value.ma_giam_gia = ''
}

function handleUpdatePaymentMethod(method) {
  paymentMethod.value = method
  OrderInfo.value.phuong_thuc_thanh_toan = method
}

function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms))
}
async function handleSubmit() {
  if (!isShippingValid.value) {
    formError.value = 'Vui lòng điền đầy đủ họ tên, số điện thoại, địa chỉ và thành phố.'
    props.poperror('Vui lòng nhập đủ thông tin!')
    return
  }
  formError.value = ''
  isSubmitting.value = true
  OrderInfo.value.dia_chi = shippingInfo.value.address + " " + shippingInfo.value.city
  OrderInfo.value.ghi_chu = shippingInfo.value.note

  const data = await CreateOrder(OrderInfo.value)

  if(data.status === "success") {
    const clear = await ClearCart()

    await sleep(2000)
    props.popsuccess('Đặt hàng thành công')
    await sleep(1000)
    route.push("/")
  } else {
    props.poperror('Không thể tạo đơn hàng')
    isSubmitting.value = false
  }
}
</script>

<template>
  <div class="checkout">
    <div class="checkout-inner">
      <header class="checkout-header">
        <h1>Thanh toán</h1>
        <p>Kiểm tra lại thông tin trước khi đặt hàng.</p>
      </header>

      <div class="checkout-grid">
        <!-- Cột trái: các bước nhập thông tin -->
        <div class="checkout-main">
          <ShippingForm v-model="shippingInfo" />
          <DiscountCode 
          :validate-code="checkDiscountCode" 
          :subtotal="subtotal"
          @applied="handleDiscountApplied"
          @removed="handleDiscountRemoved"
           />
          <PaymentMethod
            v-model="paymentMethod"
            :qr-image="qrImageUrl"
            :bank-info="bankInfo"
            @update:model-value="handleUpdatePaymentMethod"
          />
          

          <p v-if="formError" class="form-error">{{ formError }}</p>
        </div>

        <!-- Cột phải: tóm tắt đơn hàng, sticky khi cuộn -->
        <div class="checkout-side">
          <OrderSummary
            :items="items"
            :shipping="shippingFee"
            :subtotal="subtotal"
            :discount="discount"
            :disabled="isSubmitting"
            @submit="handleSubmit"
          />
        </div>
      </div>
    </div>
  </div>
</template>



<style scoped>
.checkout {
  --ink: #1C1B1A;
  --paper: #F6F3EE;
  --panel: #FFFFFF;
  --amber: #C7702A;
  --amber-soft: #F0DCC9;
  --sage: #6B7F5B;
  --line: #E4DFD6;
  --muted: #8A8377;

  min-height: 100vh;
  background: var(--paper);
  font-family: 'Inter', sans-serif;
  color: var(--ink);
  padding: 40px 24px 80px;
}

.checkout-inner {
  max-width: 980px;
  margin: 0 auto;
}

.checkout-header {
  margin-bottom: 28px;
}

.checkout-header h1 {
  font-family: 'Fraunces', serif;
  font-weight: 700;
  font-size: 30px;
  letter-spacing: -0.01em;
}

.checkout-header p {
  margin-top: 6px;
  font-size: 14px;
  color: var(--muted);
}

.checkout-grid {
  display: grid;
  grid-template-columns: 1.4fr 1fr;
  gap: 24px;
  align-items: start;
}

.checkout-main {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-error {
  font-size: 13.5px;
  color: #B33A3A;
  background: #FBEAEA;
  border: 1px solid #E9C6C6;
  border-radius: 10px;
  padding: 10px 14px;
}

@media (max-width: 900px) {
  .checkout-grid {
    grid-template-columns: 1fr;
  }
  .checkout-side {
    order: -1;
  }
}

</style>
