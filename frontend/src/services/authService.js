// src/services/authService.js
//
// Tách riêng các lời gọi API liên quan đến xác thực người dùng,
// để store (auth.js) và component chỉ lo quản lý state/UI,
// không cần biết chi tiết endpoint, header, hay cách xử lý lỗi HTTP.

const API_BASE = import.meta.env.VITE_API_BASE_URL

/**
 * Đăng nhập với email và mật khẩu.
 * @param {string} email
 * @param {string} password
 * @returns {Promise<{ status: string, session_id?:string ,err? string }>}
 */
export async function Login(email, password) {

    const res = await fetch(`${API_BASE}/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password })
    })

    return await res.json()
}

/**
 * Đăng xuất (nếu backend có endpoint logout).
 * 
 * @returns {Promise<void>}
 */
export async function Logout() {

    const res = await fetch(`${API_BASE}/auth/logout`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'session_id' : localStorage.getItem('session_id'),
      }
    })

}

/**
 * Đăng xuất (nếu backend có endpoint logout).
 * @param {string} token - JWT hoặc session token
 * @returns {Promise<void>}
 */

export async function GetUserData() {

    const res = await fetch(`${API_BASE}/user/`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
        'session_id': localStorage.getItem('session_id') // lấy từ localStorage
      }})
    return await res.json()
}

export async function CheckAuthStatus() {

  const res = await fetch(`${API_BASE}/auth/check`, {
    method: 'GET',
    headers: {
      'Content-Type': 'application/json',
      'session_id': localStorage.getItem('session_id') // lấy từ localStorage
    }})

    return await res.json()
}
