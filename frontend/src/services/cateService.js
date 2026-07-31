// src/services/categoryService.js
//
// Tách riêng các lời gọi API liên quan đến danh mục sản phẩm ra file này,
// để component (CategoryList.vue, Sidebar.vue, FilterView.vue) chỉ lo hiển thị UI,
// không cần biết chi tiết endpoint, header, hay cách xử lý lỗi HTTP.

const API_BASE = import.meta.env.VITE_API_BASE_URL

/**
 * Lấy toàn bộ danh mục sản phẩm từ backend.
 * @returns {Promise<Array>} - Mảng danh mục, mỗi danh mục là object { id, ten_danh_muc, ... }
 */
export async function fetchAllCategories() {

    const res = await fetch(`${API_BASE}/product/categories`, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' }
    })


    return await res.json()
    // Backend cần trả về mảng JSON: [{ id: 1, ten_danh_muc: 'Điện thoại' }, ...]

}
