package auth_models

type User struct {
	NguoiDungID uint   `json:"nguoi_dung_id" gorm:"PrimaryKey"`
	HoTen       string `json:"ho_ten"`
	Email       string `json:"email"`
	MatKhau     string `json:"mat_khau"`
	SoDienThoai string `json:"so_dien_thoai"`
	VaiTro      string `json:"vai_tro" ` // ADMIN, STAFF, USER
	TrangThai   string `json:"trang_thai"`
}

type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
