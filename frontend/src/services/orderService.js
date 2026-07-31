const API_BASE = import.meta.env.VITE_API_BASE_URL

/**
 * @param {Object} params
 * @param {Array} params.chitietdonhang
 * @param {string} params.phuongthucthanhtoan
 * @param {number} params.tongtien
 * @param {string} params.magiamgia
 *
 * @param {string} session_id
 * @returns {Promise<Array>} - Mảng sản phẩm trong giỏ
 */
export async function CreateOrder(input) {

    const res = await fetch(`${API_BASE}/orders/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'session_id': localStorage.getItem('session_id')
      },
      body: JSON.stringify(input)
    })

    return await res.json()

}

/**
 * 
 * @returns {Promise<Array>} - Mảng sản phẩm trong giỏ
 */
export async function GetOrderByUser() {

    const res = await fetch(`${API_BASE}/orders/by-user`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
        'session_id': localStorage.getItem('session_id')
      }
    })

    return await res.json()

}

export async function GetOrderByOrder(madon) {

    const res = await fetch(`${API_BASE}/orders/by-code/${madon}`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
        'session_id': localStorage.getItem('session_id')
      },
    })

    return await res.json()

}
