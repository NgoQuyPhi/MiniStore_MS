// src/services/discountService.js
//
// Tách riêng các lời gọi API liên quan đến mã giảm giá ra file này,
// để component (DiscountCode.vue, CheckoutView.vue) chỉ lo hiển thị UI,
// không cần biết chi tiết endpoint, header, hay cách xử lý lỗi HTTP.
 
const API_BASE = import.meta.env.VITE_API_BASE_URL
 
/**
 * Kiểm tra mã giảm giá với backend.
 * @param {string} code - Mã giảm giá khách nhập, ví dụ "GIAM10"
 * @param {number} subtotal - Tạm tính đơn hàng, dùng để backend tính % giảm hoặc kiểm tra điều kiện tối thiểu
 * @returns {Promise<{ valid: boolean, amount?: number, message?: string }>}
 */
export async function checkDiscountCode(code, subtotal) {
  try {
    const res = await fetch(`${API_BASE}/orders/discount/validate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ code, subtotal })
    })
 
    if (!res.ok) {
      // Backend trả lỗi 4xx/5xx — vẫn cố đọc message nếu có
      const err = await res.json().catch(() => null)
      return { valid: false, message: err?.message || 'Mã giảm giá không hợp lệ.' }
    }
 
    return await res.json()
    // Backend cần trả về đúng dạng: { valid: true, amount: 50000 }
    // hoặc: { valid: false, message: "Mã đã hết hạn" }
  } catch (e) {
    return { valid: false, message: 'Không thể kết nối tới server, vui lòng thử lại.' }
  }
}
 