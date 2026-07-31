const API_BASE = import.meta.env.VITE_API_BASE_URL

/**

 *
 * @param {Object} infoData
 * @returns {Promise<Array>} - Mảng sản phẩm trong giỏ
 */
export async function UpdateUserData(input) {

    const res = await fetch(`${API_BASE}/user/users`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        'session_id': localStorage.getItem('session_id')
      },
      body: JSON.stringify(input)
    })
    return await res.json()
}

export async function ChangePassword(input) {
    const res = await fetch(`${API_BASE}/user/change-password`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        'session_id': localStorage.getItem('session_id')
      },
      body: JSON.stringify(input)
    })
    return await res.json()
}

export async function Register(input) {
    const res = await fetch(`${API_BASE}/user/register`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(input)
    })

    return await res.json()
}
