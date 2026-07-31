// src/services/cartService.js
//
// Tách riêng các lời gọi API liên quan đến giỏ hàng,
// để store và component chỉ lo quản lý state/UI.

const API_BASE = import.meta.env.VITE_API_BASE_URL

/**
 * Lấy toàn bộ giỏ hàng của user.
 * @param {string} session_id
 * @returns {Promise<Array , Array>} - Mảng sản phẩm trong giỏ
 */
export async function GetCart(session_id) {

    const res = await fetch(`${API_BASE}/cart/`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
        'session_id': session_id
      }
    })

    return await res.json()

}

/**
 * Cập nhật số lượng sản phẩm trong giỏ.
 * @param {string} ma_sp - Mã sản phẩm
 * @param {number} so_luong - Số lượng mới
 * @param {string} session_id
 */
export async function updateCart(ma_sp, so_luong, session_id) {

    const res = await fetch(`${API_BASE}/cart/upd`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        'session_id': session_id
      },
      body: JSON.stringify({ ma_sp, so_luong })
    })

    return await res.json()

}

/**
 * Thêm sản phẩm vào giỏ hàng.
 * @param {string} ma_sp - Mã sản phẩm
 * @param {string} session_id
 */
export async function addToCart(ma_sp, session_id) {

    const res = await fetch(`${API_BASE}/cart/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'session_id': session_id
      },
      body: JSON.stringify({ ma_sp })
    })

    return await res.json()

}

/**
 * Xóa sản phẩm khỏi giỏ hàng.
 * @param {string} ma_sp - Mã sản phẩm
 * @param {string} session_id
 */
export async function removeFromCart(ma_sp, session_id) {

    const res = await fetch(`${API_BASE}/cart/del`, {
      method: 'DELETE',
      headers: {
        'Content-Type': 'application/json',
        'session_id': session_id
      },
      body: JSON.stringify({ ma_sp })
    })
    return await res.json()

}

export async function ClearCart() {
    const res = await fetch(`${API_BASE}/cart/clear`, {
      method: 'DELETE',
      headers: {
        'Content-Type': 'application/json',
        'session_id': localStorage.getItem('session_id')
      }
    })
    return await res.json()
}