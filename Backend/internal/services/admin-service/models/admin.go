package admin_models

import "time"

type Stats struct {
	RevenueToday    float32
	RevenueChange   float32
	NewOrders       int
	OrdersChange    float32
	NewCustomers    int
	CustomersChange float32
	PendingOrders   int
}

type DailyRevenueRaw struct {
	Ngay         time.Time `json:"ngay"`
	TongSoDon    int64     `json:"tong_so_don"`
	TongDoanhThu float32   `json:"tong_doanh_thu"`
}
type DailyRevenue struct {
	Ngay         string
	TongSoDon    int64
	TongDoanhThu float32
}
