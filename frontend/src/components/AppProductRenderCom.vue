<script setup>
import { ref, onMounted, computed } from 'vue'

import { Notyf } from 'notyf'
import 'notyf/notyf.min.css'




const props = defineProps({
  selectedCategory: {
    type: Array,
    default: () => []
  },
  SessionID:{type:String, default: ''}
  ,
  products: {
    type: Array,
    required: true
  },
  AddToCart: {
    type: Function,
    required: true
  },
  popsuccess:{type:Function},
  poperror:{type:Function}
})
const filteredProducts = computed(() => {
  if (props.selectedCategory.length === 0 || props.selectedCategory.includes(0)) {
    return props.products
  }
  
  return props.products.filter(product => props.selectedCategory.includes(product.danh_muc_id));
}
)
function addToCart(ma_sp) {
  const p = props.products.find(p => p.ma_sp === ma_sp)
  
  const session_id = props.SessionID
  if(session_id){
    props.AddToCart(ma_sp,session_id)
    props.popsuccess('Đã thêm sản phẩm vào giỏ hàng')
  } else {
    console.log(props.session_id)
    props.poperror("Bạn cần đăng nhập để thêm sản phẩm vào giỏ hàng")
  }
  
  
}





</script>

<template>
  <div class="product-list">
    <div v-for="product in filteredProducts"
      :key="product.ten_sp" 
      class="card"
      @click="addToCart(product.ma_sp)">
        <div class="image"><img :src="'http://localhost:8090/' + product.image" :alt="product.ten_sp" class="product-img" /></div>
        <span class="ten_sp">{{product.ten_sp}}</span>
        <span class="price">{{ product.gia_ban }}đ/{{ product.don_vi }}</span>
    </div>
  </div>
</template>




<style scoped>
.product-list {
  padding-top: 20px;
  display: grid;
  grid-template-columns: repeat(4, 1fr);

  position: relative;
  justify-items: center;
  gap: 20px;
  width:60%;
  left: 20%;
}



.add-btn {
  background: orange;
  color: white;
  border: none;
  padding: 8px 12px;
  border-radius: 4px;
  cursor: pointer;
}
/* From Uiverse.io by dovatgabriel */ 
  .card {
    position: relative;
    width: 11.875em;
    height: 16.5em;
    box-shadow: 0px 1px 13px rgba(0,0,0,0.1);
    cursor: pointer;
    transition: all 120ms;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #fff;
    padding: 0.5em;
    padding-bottom: 3.4em;
  }

  .card::after {
    content: "Add to Cart";
    padding-top: 1.25em;
    padding-left: 1.25em;
    position: absolute;
    left: 0;
    bottom: -60px;
    background: #00AC7C;
    color: #fff;
    height: 2.5em;
    width: 90%;
    transition: all 80ms;
    font-weight: 600;
    text-transform: uppercase;
    opacity: 0;
  }

  .card .ten_sp {
    font-family: Arial, Helvetica, sans-serif;
    font-size: 0.9em;
    position: absolute;
    left: 0.625em;
    bottom: 1.875em;
    font-weight: 400;
    color: #000;
  }

  .card .price {
    font-family: Impact, Haettenschweiler, 'Arial Narrow Bold', sans-serif;
    font-size: 0.9em;
    position: absolute;
    left: 0.625em;
    bottom: 0.625em;
    color: #000;
  }

  .card:hover::after {
    bottom: 0;
    opacity: 1;
  }

  .card:active {
    transform: scale(0.98);
  }

  .card:active::after {
    content: "Added !";
    height: 3.125em;
  }

  .text {
    max-width: 55px;
  }

.image {
  background: rgb(241, 241, 241);
  width: 100%;
  height: 100%;
  display: flex;          /* dùng flex để căn giữa */
  align-items: center;
  justify-content: center;
  overflow: hidden;       /* ẩn phần thừa */
}

.image img {
  width: 100%;
  height: 100%;
  object-fit: cover;      /* ảnh sẽ phủ kín khung */
}

</style>
