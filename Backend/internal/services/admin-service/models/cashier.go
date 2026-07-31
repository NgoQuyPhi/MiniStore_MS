package admin_models

import "time"

type Discount struct {
	Loai   string  `json:"loai"`
	GiaTri float32 `json:"gia_tri"`
}

func (Discount) TableName() string {
	return "magiamgia"
}

type DonHang struct {
	MaDon               string    `gorm:"column:ma_don" json:"ma_don"`
	NguoiDungID         uint      `gorm:"column:nguoi_dung_id" json:"nguoi_dung_id"`
	NgayDatDon          time.Time `gorm:"column:ngay_dat_don" json:"ngay_dat_don"`
	TongTien            float64   `gorm:"column:tong_tien" json:"tong_tien"`
	ChietKhau           float64   `gorm:"column:chiet_khau" json:"chiet_khau"`
	MaGiamGia           string    `gorm:"column:ma_giam_gia" json:"ma_giam_gia"`
	ThanhTien           float64   `gorm:"column:thanh_tien" json:"thanh_tien"`
	TrangThai           string    `gorm:"column:trang_thai;type:enum('DaXacNhan','ChoXacNhan','DaGiaoHang','DaHuy','DangGiaoHang')" json:"trang_thai"`
	PhuongThucThanhToan string    `gorm:"column:phuong_thuc_thanh_toan;type:enum('TienMat','ChuyenKhoan','QuetThe')" json:"phuong_thuc_thanh_toan"`
	PhiVanChuyen        float64   `gorm:"column:phi_van_chuyen" json:"phi_van_chuyen"`
}

// Tên bảng trong DB
func (DonHang) TableName() string {
	return "donhang"
}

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

type KhachVangLai struct {
	MaDon       string `json:"ma_don"`
	HoTen       string `json:"ten_khach_hang"`
	SoDienThoai string `json:"so_dien_thoai"`
}

func (KhachVangLai) TableName() string {
	return "khachmuataicho"
}
