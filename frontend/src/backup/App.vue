<script setup>
import AppHeaderCom from './components/AppHeaderCom.vue'
import AppBannerCom from './components/AppBannerCom.vue'
import CategoryTree from './components/CategoryTree.vue';
import AppProductRenderCom from './components/AppProductRenderCom.vue';
import AppFooterCom from './components/AppFooterCom.vue';
import { ref, onMounted, getCurrentInstance } from 'vue';
import axios from 'axios';
import AppCartModelCom from './components/AppCartModelCom.vue';
import ShoppingCart from './components/ShoppingCart.vue';

const treeData = ref([]);
const rawData = ref([]); // Dữ liệu gốc để lưu trữ tất cả các danh mục

onMounted(async () => {
  const res = await axios.get("http://localhost:8090/product/categories"); // lấy từ MySQL qua API
  treeData.value = buildTree(res.data);
  rawData.value = res.data; // Lưu dữ liệu gốc để sử dụng sau này
});

const products = ref([]);

onMounted(async () => {
  try {
    const res = await axios.get('http://localhost:8090/product/all')
    products.value = res.data
  } catch (err) {
    console.error('Lỗi khi gọi API:', err)
  }
})

function handleCategorySelected(cat) {
  selectedCategory.value = getAllCategoryIds(cat.danh_muc_id, rawData.value);
  console.log('Selected Category ID:', selectedCategory.value);
}
function getAllCategoryIds(selectedId, categories) {
  const ids = [selectedId];
  categories.forEach(cat => {
    if (cat.danh_muc_cha_id === selectedId) {
      ids.push(...getAllCategoryIds(cat.danh_muc_id, categories));
    }
  });
  return ids;
}

const selectedCategory = ref([])
const cartItems = ref([])

function addToCart(ma_sp) {
  const product = products.value.find(p => p.ma_sp === ma_sp);
  if (product) {
    const existingItem = cartItems.value.find(item => item.ma_sp === ma_sp);
    if (existingItem) {
      existingItem.quantity += 1;
    } else {
      cartItems.value.push({ ...product, quantity: 1 });
    }
  }
}

function updateItems(value) {
  cartItems = value
}


</script>

<script>
function buildTree(categories) {
  const map = {};
  const roots = [];

  categories.forEach(cat => {
    map[cat.danh_muc_id] = { ...cat, children: [] };
  });

  categories.forEach(cat => {
    if (cat.danh_muc_cha_id) {
      map[cat.danh_muc_cha_id].children.push(map[cat.danh_muc_id]);
    } else {
      roots.push(map[cat.danh_muc_id]);
    }
  });

  return roots;
}
</script>

<template>
  <AppHeaderCom/>
  <ShoppingCart
    :initial-items="cartItems"
  />
  <AppBannerCom />
  <CategoryTree
    :categories="treeData"
    @category-selected="handleCategorySelected"
  />
  <AppProductRenderCom 
    :selectedCategory="selectedCategory" 
    :products="products"
    @add-to-cart="addToCart"
  />
  
  <AppFooterCom />

</template>
