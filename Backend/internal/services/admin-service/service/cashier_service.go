package admin_service

import (
	configdb "MS-MS/config/database"
	admin_models "MS-MS/internal/services/admin-service/models"
	admin_repo "MS-MS/internal/services/admin-service/repo"
	"fmt"
	"log"
	"time"
)

func CashierGetDiscount(MaGiamGia string) (admin_models.Discount, string) {
	var result admin_models.Discount

	var Err string

	result, Err = admin_repo.CashierGetDiscount(MaGiamGia)

	return result, Err
}

func CashierCreateOrder(Donhang admin_models.DonHang, Chitiet []admin_models.ChiTietDonHang, hoten, sodienthoai string) (bool, string) {
	var DonHang admin_models.DonHang
	var result string
	var flag bool

	DonHang = Donhang
	DonHang.MaDon = GenerateOrderCode()
	DonHang.NgayDatDon = time.Now()
	DonHang.PhiVanChuyen = 0
	DonHang.TrangThai = "DaGiaoHang"

	if hoten != "" && sodienthoai != "" {
		temp := GetCustomerID(sodienthoai)

		if temp == 0 {
			Khachtaicho := admin_models.KhachVangLai{
				MaDon:       DonHang.MaDon,
				HoTen:       hoten,
				SoDienThoai: sodienthoai,
			}

			configdb.DB.Create(&Khachtaicho)
		} else {
			DonHang.NguoiDungID = uint(temp)
		}
	}

	if DonHang.MaGiamGia != "" {
		var Chietkhau float64
		var err error
		if Chietkhau, err = ApplyDiscount(float32(DonHang.TongTien), DonHang.MaGiamGia); err != nil {
			result = "Mã giảm giá không hợp lệ hoặc đã hết hạn"
			flag = false
			return flag, result
		}
		DonHang.ThanhTien = DonHang.TongTien - Chietkhau
		DonHang.ChietKhau = Chietkhau
	} else {
		DonHang.ThanhTien = DonHang.TongTien
	}

	log.Print(DonHang)

	for i := range Chitiet {
		Chitiet[i].MaDon = DonHang.MaDon
	}

	flag, result = admin_repo.CashierCreateOrder(DonHang, Chitiet)

	return flag, result

}

func ApplyDiscount(tongtien float32, code string) (float64, error) {
	var discount admin_models.Discount
	if err := configdb.DB.Where("ma_giam_gia = ? AND ngay_bat_dau <= NOW() AND ngay_ket_thuc >= NOW()", code).First(&discount).Error; err != nil {
		return 0, fmt.Errorf("Mã giảm giá không hợp lệ hoặc đã hết hạn")
	}

	var chietKhau float64
	switch discount.Loai {
	case "phan_tram":
		chietKhau = float64(tongtien) * float64(discount.GiaTri) / 100
	case "truc_tiep":
		chietKhau = float64(discount.GiaTri)
	}

	return chietKhau, nil
}

func GenerateOrderCode() string {
	// Lấy ngày hiện tại
	today := time.Now().Format("20060102") // YYYYMMDD

	// Đếm số đơn đã tạo trong ngày
	var count int64
	configdb.DB.Model(&admin_models.DonHang{}).
		Where("DATE(ngay_dat_don) = CURDATE()").
		Count(&count)

	// Tăng số thứ tự
	seq := count + 1

	// Sinh mã đơn
	return fmt.Sprintf("ORD-%s-%04d", today, seq)
}

func GetCustomerID(SoDienThoai string) int {

	if SoDienThoai == "" {
		return 0
	}
	var result struct {
		ID int `json:"nguoi_dung_id"`
	}

	configdb.DB.Select("nguoi_dung_id").Table("nguoidung").Where("so_dien_thoai = ?", SoDienThoai).Scan(&result)

	return result.ID

}
