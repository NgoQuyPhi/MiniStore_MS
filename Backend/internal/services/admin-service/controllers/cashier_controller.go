package admin_controllers

import (
	admin_models "MS-MS/internal/services/admin-service/models"
	admin_service "MS-MS/internal/services/admin-service/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CashierGetDiscount(c *gin.Context) {

	var input struct {
		MaGiamGia string `json:"ma_giam_gia"`
	}
	var result admin_models.Discount

	var Err string

	err := c.ShouldBindBodyWithJSON(&input)

	if err != nil {
		Err = "Mã giảm giá không hợp lệ"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	result, Err = admin_service.CashierGetDiscount(input.MaGiamGia)

	if Err != "" {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"giam_gia": result,
	})

}

func CashierCreateOrder(c *gin.Context) {

	var input struct {
		Chitiet             []admin_models.ChiTietDonHang `json:"chi_tiet"`
		TongTien            float32                       `json:"tong_tien"`
		MaGiamGia           string                        `json:"ma_giam_gia"`
		PhuongThucThanhToan string                        `json:"phuong_thuc_thanh_toan"`
		HoTen               string                        `json:"ho_ten"`
		SoDienThoai         string                        `json:"so_dien_thoai"`
	}

	var Err string
	var flag bool

	err := c.ShouldBindBodyWithJSON(&input)

	if err != nil {
		Err = "Dữ liệu nhập vào không hợp lệ"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	DonHang := admin_models.DonHang{
		MaGiamGia:           input.MaGiamGia,
		PhuongThucThanhToan: input.PhuongThucThanhToan,
		TongTien:            float64(input.TongTien),
	}

	flag, Err = admin_service.CashierCreateOrder(DonHang, input.Chitiet, input.HoTen, input.SoDienThoai)

	if !flag {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "failed",
			"error":  Err,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Tạo Đơn Thành Công",
	})

}
