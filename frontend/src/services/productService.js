// src/services/productService.js
//
// Tách riêng các lời gọi API liên quan đến sản phẩm ra file này,
// để component (ProductList.vue, SearchView.vue, CheckoutView.vue) chỉ lo hiển thị UI,
// không cần biết chi tiết endpoint, header, hay cách xử lý lỗi HTTP.

const API_BASE = import.meta.env.VITE_API_BASE_URL

/**
 * Lấy toàn bộ danh sách sản phẩm từ backend.
 * @returns {Promise<Array>} - Mảng sản phẩm, mỗi sản phẩm là object { id, name, price, ... }
 */
export async function fetchAllProducts() {
  try {
    const res = await fetch(`${API_BASE}/product/all`, {
      method: 'GET',
    })

    if (!res.ok) {
      const err = await res.json().catch(() => null)
      throw new Error(err?.message || 'Không thể lấy danh sách sản phẩm.')
    }

    return await res.json()
    // Backend cần trả về mảng JSON: [{ id: 1, name: 'Sản phẩm A', price: 100000 }, ...]
  } catch (e) {
    console.error('Lỗi khi gọi API products:', e)
    return []
  }
}