<script setup>
import AppBannerCom from '../components/AppBannerCom.vue'
import AppHeaderCom from '../components/AppHeaderCom.vue'
import AppFooterCom from '../components/AppFooterCom.vue'
import ShoppingCart from '../components/ShoppingCart.vue'
import CategoryTree from '../components/CategoryTree.vue'
import AppProductRenderCom from '../components/AppProductRenderCom.vue'
import { onMounted, ref } from 'vue'
import { fetchAllCategories } from '../services/cateService.js'
import { updateCart,removeFromCart,addToCart } from '../services/cartService.js'

const CateData = ref([])
const Rawtree = ref([])

const selectedCategory = ref([])


const props = defineProps({
  products:{type:Array,required:true},
  isauth:{type :Boolean, required:true},
  session_id:{type:String, default: ''},
  user_data:{type:Object},
  popsuccess:{type:Function},
  poperror:{type:Function},
  changepass:{type:Function, default : null},
  register:{type:Function, default : null},
})


onMounted(async () => {
    const data = await fetchAllCategories()
    Rawtree.value = data
    CateData.value = buildTree(Rawtree.value)

})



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

function handleCategorySelected(cat) {
  selectedCategory.value = getAllCategoryIds(cat.danh_muc_id, Rawtree.value)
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

</script>

<template>
    <AppBannerCom/>
    <ShoppingCart
    :-session-i-d="props.session_id"
    :-products="props.products"
    :-update-item="updateCart"
    :-delete-item="removeFromCart"
    :popsuccess="props.popsuccess"
    :poperror="props.poperror"/>
    <CategoryTree
    :categories="CateData"
    @category-selected="handleCategorySelected"/>
    <AppProductRenderCom
    :products="props.products"
    :-session-i-d="props.session_id"
    :selected-category="selectedCategory"
    :-add-to-cart="addToCart"
    :popsuccess="props.popsuccess"
    :poperror="props.poperror"/>
    <AppFooterCom/>
</template>