package models

type Cart struct {
	CartData []CartItem
}

type CartItem struct {
	SoLuong uint    `gorm:"column:so_luong" json:"so_luong"`
	MaSP    string  `gorm:"column:ma_sp" json:"ma_sp"`
	GiaBan  float64 `gorm:"column:gia_ban" json:"gia_ban"`
}

type CartItemToAdd struct {
	NguoiDungID uint `gorm:"primaryKey;column:nguoi_dung_id" json:"nguoi_dung_id"`
	CartItem
}

type SanPham struct {
	TenSP  string  `gorm:"column:ten_sp" json:"ten_sp"`
	MaSP   string  `gorm:"column:ma_sp" json:"ma_sp"`
	DonVi  string  `gorm:"column:don_vi" json:"don_vi"`
	GiaBan float64 `gorm:"column:gia_ban" json:"gia_ban"`
}
