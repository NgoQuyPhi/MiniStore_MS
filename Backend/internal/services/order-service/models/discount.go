package models

import "time"

type MaGiamGia struct {
	ID            uint      `gorm:"primaryKey;column:id" json:"id"`
	MaGiamGia     string    `gorm:"column:ma_giam_gia" json:"ma_giam_gia"`
	Loai          string    `gorm:"column:loai;type:enum('truc_tiep','phan_tram')" json:"loai"` // trực tiếp hoặc phần trăm
	GiaTri        int64     `gorm:"column:gia_tri" json:"gia_tri"`                              // giá trị giảm
	NgayBatDau    time.Time `gorm:"column:ngay_bat_dau" json:"ngay_bat_dau"`
	NgayKetThuc   time.Time `gorm:"column:ngay_ket_thuc" json:"ngay_ket_thuc"`
	SoLuongConLai int64     `gorm:"column:so_luong_con_lai" json:"so_luong_con_lai"`
}

// Tên bảng trong DB
func (MaGiamGia) TableName() string {
	return "magiamgia"
}
