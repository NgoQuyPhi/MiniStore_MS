package admin_repo

import (
	configdb "MS-MS/config/database"
	admin_models "MS-MS/internal/services/admin-service/models"
)

func CashierGetDiscount(MaGiamGia string) (admin_models.Discount, string) {

	var result admin_models.Discount

	var Err string

	err := configdb.DB.Select("loai,gia_tri").Where("ma_giam_gia = ?", MaGiamGia).First(&result).Error

	if err != nil {
		Err = "Không thể tìm thấy mã giảm giá này" + MaGiamGia
		return admin_models.Discount{}, Err
	}

	return result, ""
}

func CashierCreateOrder(Donhang admin_models.DonHang, ChiTiet []admin_models.ChiTietDonHang) (bool, string) {

	var result string

	tx := configdb.DB.Begin()

	err := tx.Create(&Donhang).Error
	if err != nil {
		tx.Rollback()
		result = "Không thể tạo đơn hàng lúc này!"
		return false, result
	}

	for _, v := range ChiTiet {
		err := tx.Create(v).Error
		if err != nil {
			tx.Rollback()
			result = "Không thể tạo đơn hàng lúc này!"
			return false, result
		}
	}

	tx.Commit()
	result = "Tạo đơn hàng thành công"
	return true, result

}
