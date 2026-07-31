package models

type ChiTietDonHang struct {
	MaDon   string  `gorm:"column:ma_don" json:"ma_don"`     // mã đơn hàng, tham chiếu tới donhang.ma_don
	MaSP    string  `gorm:"column:ma_sp" json:"ma_sp"`       // mã sản phẩm
	SoLuong int     `gorm:"column:so_luong" json:"so_luong"` // số lượng sản phẩm
	GiaBan  float64 `gorm:"column:gia" json:"gia_ban"`       // giá tại thời điểm mua
}

// Tên bảng trong DB
func (ChiTietDonHang) TableName() string {
	return "chitietdonhang"
}
