<!-- CategoryTree.vue -->
<template>
  <div class="category">
    <h1>Danh mục sản phẩm</h1>
  </div>

  <ul class="category-root">
    <li
      v-for="cat in props.categories"
      :key="cat.danh_muc_id"
      class="category-item"
    >
      <span
        class="category-btn"
        @click="selectCategory(cat)"
      >
        {{ cat.ten_danh_muc }}
        <span v-if="cat.children.length" class="arrow">▾</span>
      </span>

      <ul v-if="cat.children.length" class="category-dropdown">
        <li v-for="child in cat.children" :key="child.danh_muc_id">
          <span
            class="category-btn child-btn"
            @click.stop="selectCategory(child)"
          >
            {{ child.ten_danh_muc }}
          </span>
        </li>
      </ul>
    </li>
  </ul>
</template>

<script setup>
const props = defineProps({
  categories: { type: Array, required: true }
})
const emit = defineEmits(['category-selected'])

function selectCategory(cat) {
  emit('category-selected', cat)
}
</script>

<style scoped>
.category {
  text-align: center;
  margin-top: 20px;
}

.category-root {
  position: relative;
  list-style: none;
  left: 20%;
  width: 60%;
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  padding-left: 0;
}

.category-item {
  position: relative;
}

.category-btn {
  cursor: pointer;
  padding: 10px 24px;
  border-radius: 50px;
  display: inline-flex;
  align-items: center;
  transition: all 0.3s ease;
  font-size: 14px;
  color: #333;
  background-color: #f8f8f8;
  border: 2px solid #e0e0e0;
  font-weight: 500;
  white-space: nowrap;
  user-select: none;
}

.category-btn:hover {
  background-color: #007bff;
  color: #ffffff;
  border-color: #0056b3;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 123, 255, 0.35);
}

.arrow {
  font-size: 10px;
  transition: transform 0.3s ease;
}

.category-item:hover .arrow {
  transform: rotate(180deg);
}

.category-dropdown {
  list-style: none;
  padding: 8px 0;
  margin: 0;
  position: absolute;
  top: 100%;
  left: 50%;
  transform: translateX(-50%);
  background-color: #ffffff;
  border: 1px solid #e0e0e0;
  border-radius: 12px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
  min-width: 200px;
  z-index: 1000;
  opacity: 0;
  visibility: hidden;
  transition: all 0.25s ease;
  margin-top: 8px;
  overflow: hidden;
}

.category-dropdown li {
  margin: 0;
  padding: 0;
}

.category-item:hover .category-dropdown {
  opacity: 1;
  visibility: visible;
  margin-top: 4px;
}

.category-dropdown li {
  margin: 0;
  padding: 0;
}

.child-btn {
  width: 100%;
  border-radius: 0;
  border: none;
  background-color: transparent;
  padding: 10px 20px;
  text-align: left;
  justify-content: flex-start;
  box-sizing: border-box;
}

.child-btn:hover {
  background-color: #e8f4ff;
  color: #007bff;
  border-color: transparent;
  transform: none;
  box-shadow: none;
  border-radius: 0;
}
</style>