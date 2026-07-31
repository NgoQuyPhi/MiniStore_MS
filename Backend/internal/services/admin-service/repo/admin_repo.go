package admin_repo

import (
	configdb "MS-MS/config/database"
	admin_models "MS-MS/internal/services/admin-service/models"
	auth_models "MS-MS/internal/services/auth-service/models"
	"MS-MS/internal/services/order-service/models"
	product_models "MS-MS/internal/services/product-service/models"
	user_models "MS-MS/internal/services/user-service/model"
	"errors"
	"log"

	"gorm.io/gorm"
)

func GetRevenueByDay(time string) (float32, string) {

	var TotalRevenue float32
	var Err string

	err := configdb.DB.
		Table("donhang").
		Select("COALESCE(SUM(thanh_tien), 0) as doanh_thu").
		Where("DATE(ngay_dat_don) = ?", time).
		Scan(&TotalRevenue).Error

	if err != nil {
		Err = ("Không thể lấy dữ liệu doanh thu ngày " + time)
		return 0, Err
	}
	return TotalRevenue, ""
}

func GetNewOrderByDay(time string) (int64, string) {
	var CountNewOrder int64

	var Err string

	err := configdb.DB.
		Table("donhang").
		Where("DATE(ngay_dat_don) = ?", time).
		Count(&CountNewOrder).Error
	if err != nil {
		Err = ("Không thể lấy dữ liệu đơn hàng ngày " + time)
		log.Print(err)
		return 0, Err
	}
	return CountNewOrder, ""
}

func GetNewGetNewUserByDay(time string) (int64, string) {
	var CountNewUser int64

	var Err string

	err := configdb.DB.
		Table("nguoidung").
		Select("Count(*)").
		Where("DATE(tao_luc) = ?", time).
		Scan(&CountNewUser).Error
	if err != nil {
		Err = ("Không thể lấy dữ liệu người dùng mới ngày " + time)
		return 0, Err
	}

	if CountNewUser == 0 {
		Err = ("Ngày " + time + " không có khách hàng đăng kí mới")
		return 0, Err
	}
	return CountNewUser, ""
}

func GetPendingOrder() (int64, string) {
	var countPendingOrder int64

	var Err string

	err := configdb.DB.
		Table("donhang").
		Where("trang_thai = ? ", "ChoXacNhan").
		Count(&countPendingOrder).Error
	if err != nil {
		Err = ("Không thể lấy dữ liệu!")
		log.Print(err)
		return 0, Err
	}
	return countPendingOrder, ""
}
func GetListPendingOrder() ([]models.DonHang, string) {
	var ListPendingOrder []models.DonHang

	var Err string

	err := configdb.DB.
		Table("donhang").
		Where("trang_thai = ? ", "ChoXacNhan").
		Scan(&ListPendingOrder).Error
	if err != nil {
		Err = ("Không tìm thấy đơn hàng chờ xác nhận!")
		log.Print(err)
		return nil, Err
	}
	return ListPendingOrder, ""
}

func GetListHotSale(time string) ([]product_models.HotSale, string) {

	var ListHotSale []product_models.HotSale

	var Err string

	err := configdb.DB.Table("sanpham AS sp").
		Select(" sp.ten_sp, SUM(ct.so_luong) AS da_ban, sp.gia_ban").
		Joins("JOIN chitietdonhang ct ON sp.ma_sp = ct.ma_sp").
		Joins("JOIN donhang dh ON ct.ma_don = dh.ma_don").
		Where("DATE(dh.ngay_dat_don) = ?", time).
		Group("sp.ma_sp, sp.ten_sp, sp.gia_ban").
		Order("da_ban DESC").
		Limit(3).
		Scan(&ListHotSale).Error

	if err != nil {
		Err = ("Không thể lấy dữ liệu đơn hàng ngày " + time)
		log.Print(err)
		return nil, Err
	}

	return ListHotSale, ""

}

func GetAllProduct() ([]product_models.AdminGetAllProduct, string) {
	var Product []product_models.AdminGetAllProduct

	var Err string

	err := configdb.DB.Table("sanpham").
		Select("sanpham.*, danhmuc.ten_danh_muc").
		Joins("JOIN danhmuc ON sanpham.danh_muc_id = danhmuc.danh_muc_id").
		Scan(&Product).
		Error

	if err != nil {
		Err = "Không thể lấy dữ liệu sản phẩm!"
		return nil, Err
	}

	return Product, ""
}

func GetAllOrder() ([]models.AdminAllOrder, string) {
	var Orders []models.AdminAllOrder

	var Err string

	err := configdb.DB.
		Select("donhang.*,nguoidung.ho_ten,nguoidung.so_dien_thoai").
		Table("donhang").
		Joins("LEFT JOIN nguoidung on donhang.nguoi_dung_id = nguoidung.nguoi_dung_id").
		Scan(&Orders).Error

	if err != nil {
		Err = "Không thể lấy dữ liệu sản phẩm!"
		return nil, Err
	}

	return Orders, ""
}

func GetAllUser() ([]user_models.AdminGetAllUser, string) {

	var AllUser []user_models.AdminGetAllUser

	var TongDon []Test

	var Err string

	err := configdb.DB.
		Table("nguoidung AS nd").
		Select(`nd.*,
            COALESCE(SUM(dh.thanh_tien), 0) AS tong_chi_tieu`).
		Joins("LEFT JOIN donhang dh ON nd.nguoi_dung_id = dh.nguoi_dung_id").
		Group("nd.nguoi_dung_id, nd.ho_ten").
		Scan(&AllUser).Error

	err = configdb.DB.
		Table("nguoidung AS nd").
		Select(`nd.nguoi_dung_id, 
            COUNT(dh.nguoi_dung_id) AS tong_so_don`).
		Joins("LEFT JOIN donhang dh ON nd.nguoi_dung_id = dh.nguoi_dung_id").
		Group("nd.nguoi_dung_id, nd.ho_ten").
		Scan(&TongDon).Error

	for i := range AllUser {
		AllUser[i].TongSoDonHang = TongDon[i].TongSoDon
	}
	if err != nil {
		Err = "Không thể lấy dữ liệu người dùng!"
		return nil, Err
	}

	return AllUser, ""

}

func GetAllCate() ([]Cate, string) {
	var AllCate []Cate

	var Err string

	err := configdb.DB.Table("danhmuc").Find(&AllCate).Error

	if err != nil {
		Err = "Khong the lay du lieu danh muc"

		return nil, Err
	}

	return AllCate, ""
}

func DeleteProduct(id int) string {
	var Err string
	err := configdb.DB.Table("anhsanpham").Where("id = ?", id).Delete(nil).Error

	if err != nil {
		Err = "Không thể xóa sản phẩm!"
		return Err
	}

	err = configdb.DB.Table("sanpham").Where("id = ?", id).Delete(nil).Error

	if err != nil {
		Err = "Không thể xóa sản phẩm!"
		return Err
	}

	return ""

}

func ChangeOrderStatus(madon, status string) string {
	var Err string

	err := configdb.DB.Table("donhang").Where("ma_don = ?", madon).UpdateColumn("trang_thai", status).Error

	if err != nil {
		log.Print(err)
		Err = "Không thể thay đổi trạng thái đơn hàng này!"
		return Err
	}

	return ""
}

func GetOrderByCode(madon string) (models.AdminAllOrder, string) {
	var Res models.AdminAllOrder

	var Err string

	err := configdb.DB.
		Select("donhang.*,nguoidung.ho_ten,nguoidung.so_dien_thoai").
		Table("donhang").
		Joins("LEFT JOIN nguoidung on donhang.nguoi_dung_id = nguoidung.nguoi_dung_id").
		Where("donhang.ma_don = ?", madon).
		Scan(&Res).Error

	if err != nil {
		log.Print(err)
		Err = "Không thể tìm thấy đơn hàng"
		return Res, Err
	}

	return Res, ""
}

func GetOrderDetailByCode(madon string) (models.OrderDetailByAdmin, string) {

	var RES = models.OrderDetailByAdmin{}

	var Err string
	var ChiTiet []models.ChiTietDonHang
	if err := configdb.DB.Where("ma_don = ?", madon).Find(&ChiTiet).Error; err != nil {
		log.Print(err)
		Err = "Không tìm thấy đơn hàng"
		return RES, Err
	}
	RES.ChiTiet = ChiTiet

	var Diachi models.Diachi
	if err := configdb.DB.Where("ma_don = ?", madon).First(&Diachi).Error; err != nil {
		log.Print(err)
		Err = "Không tìm thấy đơn hàng"
		return RES, Err
	}

	RES.Diachi = Diachi

	return RES, ""

}

func LockUser(userid int, status string) string {
	var Err string

	if status == "DangHoatDong" {
		err := configdb.DB.Table("nguoidung").Where("nguoi_dung_id = ?", userid).Update("trang_thai", "DaKhoa").Error

		if err != nil {
			log.Print(err)
			Err = "Không thể thay đổi trạng thái người dùng"
			return Err
		}

		return ""
	}

	err := configdb.DB.Table("nguoidung").Where("nguoi_dung_id = ?", userid).Update("trang_thai", "DangHoatDong").Error

	if err != nil {
		log.Print(err)
		Err = "Không thể thay đổi trạng thái người dùng"

		return Err
	}

	return ""

}

func SaveImage(ma_sp, filename string) string {

	var info struct {
		MaSP  string `json:"ma_sp"`
		Image string `json:"image"`
	}

	info.MaSP = ma_sp
	info.Image = "images/" + filename
	var Err string

	ts := configdb.DB.Begin()

	err := ts.Table("anhsanpham").Where("ma_sp = ?", ma_sp).UpdateColumn("is_active", "NO").Error
	if err != nil {
		ts.Rollback()

		Err = "Không thể lưu ảnh lúc này"

		return Err
	}

	err = ts.Table("anhsanpham").Create(&info).Error

	if err != nil {
		ts.Rollback()

		Err = "Không thể lưu ảnh lúc này"

		return Err
	}

	ts.Commit()

	return ""
}

func AdminLogin(input auth_models.LoginForm) (auth_models.User, string) {
	var Err string
	var user auth_models.User
	var returnIfErr = auth_models.User{}
	tx := configdb.DB.Table("nguoidung").
		Where("email = ?", input.Email).
		First(&user)

	if tx.Error != nil {
		if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			Err = "Email không tồn tại!"
			return returnIfErr, Err
		}
		Err = "Tạm thời chưa thể đăng nhập! Vui lòng thử lại sau!"
		return returnIfErr, Err
	}

	if user.TrangThai == "DaKhoa" {
		Err = "Tài Khoản của bạn đã bị khóa! Vui lòng thử lại sau."
		return returnIfErr, Err
	}

	if !CheckPass(input.Password, user.MatKhau) {
		Err = "Sai Mật Khẩu"
		return returnIfErr, Err
	}

	return user, ""

}

func GetDailyRevenue(from, to string) ([]admin_models.DailyRevenueRaw, string) {
	var results []admin_models.DailyRevenueRaw
	err := configdb.DB.Table("donhang").
		Select("DATE(ngay_dat_don) as ngay, COUNT(*) as tong_so_don, SUM(tong_tien) as tong_doanh_thu").
		Where("DATE(ngay_dat_don) BETWEEN ? AND ?", from, to).
		Group("DATE(ngay_dat_don)").
		Order("DATE(ngay_dat_don) ASC").
		Scan(&results).Error
	var Err string
	if err != nil {
		Err = "Không thể tính doanh thu từ ngày " + from + " đến ngày " + to
		return nil, Err
	}
	return results, ""

}

type Test struct {
	NguoiDungID int   `json:"nguoi_dung_id"`
	TongSoDon   int64 `json:"tong_so_don"`
}

type Cate struct {
	DanhMucID  uint   `gorm:"primaryKey;column:danh_muc_id" json:"danh_muc_id"`
	TenDanhMuc string `gorm:"column:ten_danh_muc;size:255" json:"ten_danh_muc"`
}

func CheckPass(InputPass, TruePass string) bool {
	if InputPass == TruePass {
		return true
	} else {
		return false
	}
}

func DeleteOrder(madon string) (bool, string) {
	tx := configdb.DB.Begin()

	// Xóa chi tiết đơn hàng
	if err := tx.Table("chitietdonhang").Where("ma_don = ?", madon).Delete(&admin_models.ChiTietDonHang{}).Error; err != nil {
		tx.Rollback()
		return false, "Không thể xóa chi tiết đơn hàng"
	}

	// Xóa đơn hàng
	res := tx.Table("donhang").Where("ma_don = ?", madon).Delete(&admin_models.DonHang{})
	if res.Error != nil {
		tx.Rollback()
		return false, "Không thể xóa đơn hàng lúc này"
	}
	if res.RowsAffected == 0 {
		tx.Rollback()
		return false, "Không tìm thấy đơn hàng để xóa"
	}

	tx.Commit()
	return true, "Xóa đơn hàng thành công"
}

func ChangeOrderPayMethod(madon, method string) string {
	var Err string

	err := configdb.DB.Table("donhang").Where("ma_don = ?", madon).UpdateColumn("phuong_thuc_thanh_toan", method).Error

	if err != nil {
		log.Print(err)
		Err = "Không thể thay đổi phương thúc thanh toán đơn hàng này!"
		return Err
	}

	return ""
}
