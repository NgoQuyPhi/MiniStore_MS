const API_ADMIN = import.meta.env.VITE_API_ADMIN_URL


export async function DashBoardSummary() {

    const res = await fetch(`${API_ADMIN}/admin/dashboard-summary`, {
      method: 'GET',
    })

    return await res.json()

}

export async function GetAllProduct() {
    const res = await fetch(`${API_ADMIN}/admin/product`, {
      method: 'GET',
    })

    return await res.json()
}
export async function GetAllOrder() {
    const res = await fetch(`${API_ADMIN}/admin/order`, {
      method: 'GET',
    })

    return await res.json()
}

export async function GetAllUser() {
    const res = await fetch(`${API_ADMIN}/admin/user`, {
      method: 'GET',
    })

    return await res.json()
}

export async function DeleteProducts(params) {
    const res = await fetch(`${API_ADMIN}/admin/product`, {
      method: 'DELETE',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ id: params })
    })


    return await res.json()
}

export async function UpdateOrderStatus(ma_don,trang_thai) {
      const res = await fetch(`${API_ADMIN}/admin/order`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ "ma_don" : ma_don, "trang_thai" : trang_thai })
    })
    return await res.json()
}

export async function GetOrderDetailByCode(ma_don) {
    const res = await fetch(`${API_ADMIN}/admin/order-detail/${ma_don}`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
      }
    })
    return await res.json()
}

export async function GetOrderByCode(params) {
  const res = await fetch(`${API_ADMIN}/admin/order/${params}`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
      }
    })
    return await res.json()
  
}

export async function LockUser(userId, status) {
  const res = await fetch(`${API_ADMIN}/admin/user`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
      },
      body : JSON.stringify({"nguoi_dung_id": userId, "trang_thai" : status})
    })
    return await res.json()
}

export async function UpdateProduct(formData) {

  const res = await fetch(`${API_ADMIN}/admin/product`, {
      method: 'PUT',
      body: formData
    })
    return await res.json()
  
}

export async function CreateProduct(formData) {

  const res = await fetch(`${API_ADMIN}/admin/product`, {
      method: 'POST',
      body: formData
    })
    return await res.json()
  
}

export async function AdminLogin(params) {
  const res = await fetch(`${API_ADMIN}/admin/login`, {
      method: 'POST',
      body: JSON.stringify(params)
    })

    return await res.json()
}

export async function GetDailyRevenue(from,to) {
    const res = await fetch(`${API_ADMIN}/admin/daily-revenue`, {
      method: 'POST',
      body: JSON.stringify({from:from,to:to})
    })

    return await res.json()
}

export async function GetMonthRevenue(month,year) {
    const res = await fetch(`${API_ADMIN}/admin/month-revenue`, {
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({"month":month,"year" : year})
    })

    return await res.json()
}

export async function GetYearRevenue(year) {
    const res = await fetch(`${API_ADMIN}/admin/year-revenue`, {
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({"year":year})
    })

    return await res.json()
}

export async function GetDiscount(params) {
  const res = await fetch(`${API_ADMIN}/cashier/get-discount`, {
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({"ma_giam_gia":params})
    })

    return await res.json()
}

export async function CreateOrder(params) {
  const res = await fetch(`${API_ADMIN}/cashier/create-order`, {
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(params)
    })

    return await res.json()
}

export async function DeleteOrder(params) {
  const res = await fetch(`${API_ADMIN}/admin/order`, {
      method: 'DELETE',
      header: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ma_don:params})
    })

    return await res.json()
}

export async function UpdateOrderPayMethod(madon,method) {
  const res = await fetch(`${API_ADMIN}/admin/order-paymethod`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ ma_don : madon, phuong_thuc_thanh_toan : method })
    })
    return await res.json()
}