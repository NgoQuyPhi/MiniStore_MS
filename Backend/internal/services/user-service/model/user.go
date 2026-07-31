package user_models

import "time"

type User struct {
	NguoiDungID uint      `json:"nguoi_dung_id" gorm:"PrimaryKey"`
	HoTen       string    `json:"ho_ten"`
	Email       string    `json:"email" gorm:"unique"`
	MatKhau     string    `json:"mat_khau"`
	SoDienThoai string    `json:"so_dien_thoai"`
	VaiTro      string    `json:"vai_tro" ` // ADMIN, STAFF, USER
	TaoLuc      time.Time `json:"tao_luc"`
	CapNhatLuc  time.Time `json:"cap_nhat_luc"`
	TrangThai   string    `json:"trang_thai"`
}

func (User) TableName() string {
	return "nguoidung"
}

type AdminGetAllUser struct {
	User
	TongSoDonHang int64   `json:"tong_so_don"`
	TongChiTieu   float32 `json:"tong_chi_tieu"`
}
