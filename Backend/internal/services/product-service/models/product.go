package product_models

import "time"

type SanPham struct {
	ID        uint      `gorm:"primaryKey;column:id" json:"id"`
	TenSP     string    `gorm:"column:ten_sp" json:"ten_sp"`
	MaSP      string    `gorm:"column:ma_sp" json:"ma_sp"`
	DanhMucID int       `gorm:"column:danh_muc_id" json:"danh_muc_id"`
	GiaBan    float64   `gorm:"column:gia_ban" json:"gia_ban"`
	DonVi     string    `gorm:"column:don_vi" json:"don_vi"`
	MoTa      string    `gorm:"column:mo_ta" json:"mo_ta"`
	NgayTao   time.Time `gorm:"column:ngay_tao" json:"ngay_tao"`
	ImageURL  string    `gorm:"column:image" json:"image"`
	TrangThai string    `gorm:"column:trang_thai" json:"trang_thai"`
}

type SessionData struct {
	NguoiDungID uint
	VaiTro      string
	IsAuth      bool
}

func (SanPham) TableName() string {
	return "sanpham"
}

type DanhMuc struct {
	DanhMucID    uint   `gorm:"primaryKey;column:danh_muc_id" json:"danh_muc_id"`
	TenDanhMuc   string `gorm:"column:ten_danh_muc;size:255" json:"ten_danh_muc"`
	DanhMucChaID *uint  `gorm:"column:danh_muc_cha_id" json:"danh_muc_cha_id"` // có thể null nếu là danh mục gốc
}

// Tên bảng trong DB
func (DanhMuc) TableName() string {
	return "danh_muc"
}

type HotSale struct {
	TenSP  string  `gorm:"column:ten_sp" json:"ten_sp"`
	GiaBan float64 `gorm:"column:gia_ban" json:"gia_ban"`
	DaBan  int     `json:"da_ban"`
}

type AdminGetAllProduct struct {
	SanPham
	TenDanhMuc string `json:"ten_danh_muc"`
}

type SanPhamPost struct {
	ID        uint    `gorm:"primaryKey;column:id" json:"id"`
	TenSP     string  `gorm:"column:ten_sp" json:"ten_sp"`
	MaSP      string  `gorm:"column:ma_sp" json:"ma_sp"`
	DanhMucID int     `gorm:"column:danh_muc_id" json:"danh_muc_id"`
	GiaBan    float64 `gorm:"column:gia_ban" json:"gia_ban"`
	DonVi     string  `gorm:"column:don_vi" json:"don_vi"`
	MoTa      string  `gorm:"column:mo_ta" json:"mo_ta"`
	TrangThai string  `gorm:"column:trang_thai" json:"trang_thai"`
}

func (SanPhamPost) TableName() string {
	return "sanpham"
}
