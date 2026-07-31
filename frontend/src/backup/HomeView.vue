<script setup>
import AppHeaderCom from '../components/AppHeaderCom.vue'
import AppBannerCom from '../components/AppBannerCom.vue'
import CategoryTree from '../components/CategoryTree.vue'
import AppProductRenderCom from '../components/AppProductRenderCom.vue'
import AppFooterCom from '../components/AppFooterCom.vue'
import ShoppingCart from '../components/ShoppingCart.vue'
import { ref, onMounted, onBeforeMount } from 'vue'
import { computed } from 'vue'
import {productsData} from '../stores/products.js'
import axios from 'axios'
const treeData = ref([])
const rawData = ref([]) // dữ liệu gốc để lưu tất cả danh mục
const products = ref([])
const selectedCategory = ref([])


onMounted(async () => {
  const res = await axios.get('http://localhost:8090/product/categories')
  treeData.value = buildTree(res.data)
  rawData.value = res.data
})

onMounted(async () => {
  products.value = productsData
  if(!products.value) {
    try {
    const res = await axios.get('http://localhost:8090/product/all')
    products.value = res.data
    localStorage.setItem("homepage:products",JSON.stringify(res.data))
  } catch (err) {
    console.error('Lỗi khi gọi API:', err)
  }
  }
})


function handleCategorySelected(cat) {
  selectedCategory.value = getAllCategoryIds(cat.danh_muc_id, rawData.value)
}

function getAllCategoryIds(selectedId, categories) {
  const ids = [selectedId]
  categories.forEach(cat => {
    if (cat.danh_muc_cha_id === selectedId) {
      ids.push(...getAllCategoryIds(cat.danh_muc_id, categories))
    }
  })
  return ids
}

function buildTree(categories) {
  const map = {}
  const roots = []
  categories.forEach(cat => {
    map[cat.danh_muc_id] = { ...cat, children: [] }
  })
  categories.forEach(cat => {
    if (cat.danh_muc_cha_id) {
      map[cat.danh_muc_cha_id].children.push(map[cat.danh_muc_id])
    } else {
      roots.push(map[cat.danh_muc_id])
    }
  })
  return roots
}




</script>

<template>
  <AppBannerCom />
  <ShoppingCart
  :-products="products"/>
  <CategoryTree
    :categories="treeData"
    @category-selected="handleCategorySelected"
  />
  <AppProductRenderCom
    :selectedCategory="selectedCategory"
    :products="products"
  />
</template>
