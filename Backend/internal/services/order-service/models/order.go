package models

import "time"

type DonHang struct {
	ID                  uint      `gorm:"primaryKey;column:id" json:"id"`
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

type Cart struct {
	CartData []CartItem
	TongTien float64
}

type CartItem struct {
	SoLuong uint    `gorm:"column:so_luong" json:"so_luong"`
	MaSP    string  `gorm:"column:ma_sp" json:"ma_sp"`
	GiaBan  float64 `gorm:"column:gia_ban" json:"gia_ban"`
}

type Diachi struct {
	MaDon  string `gorm:"column:ma_don" json:"ma_don"`
	DiaChi string `gorm:"column:dia_chi" json:"dia_chi"`
	GhiChu string `gorm:"column:ghi_chu" json:"ghi_chu"`
}

// Tên bảng trong DB
func (DonHang) TableName() string {
	return "donhang"
}

func (Diachi) TableName() string {
	return "diachi"
}

func (c *Cart) Caculate() {
	var total float64
	for _, v := range c.CartData {
		total += float64(v.GiaBan) * float64(v.SoLuong)
	}
	c.TongTien = total
}

type GetOrderData struct {
	Donhang DonHang
	ChiTiet []ChiTietDonHang
}

type AdminAllOrder struct {
	DonHang
	HoTen       string `json:"ho_ten"`
	SoDienThoai string `json:"so_dien_thoai"`
}

type OrderDetailByAdmin struct {
	ChiTiet []ChiTietDonHang
	Diachi  Diachi
}
