package controllers

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	"MS-MS/internal/services/order-service/models"
	"encoding/json"
	"errors"

	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Tạo đơn hàng mới từ giỏ hàng
func CreateOrder(c *gin.Context) {
	userID := c.GetUint("id") // lấy từ middleware session
	redisKey := fmt.Sprint(userID)

	var input struct {
		PhuongThucThanhToan string `json:"phuong_thuc_thanh_toan"`
		MaGiamGia           string `json:"ma_giam_gia"`
		DiaChi              string `json:"dia_chi"`
		GhiChu              string `json:"ghi_chu"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "dữ liệu không hợp lệ",
			"status": "failed",
		})
		return
	}

	var CartData models.Cart
	var Chitiet []models.ChiTietDonHang

	data, _ := configredis.RedisClient.Get(configredis.Ctx, redisKey).Result()

	json.Unmarshal([]byte(data), &CartData)
	CartData.Caculate()

	Order := models.DonHang{
		NguoiDungID:         userID,
		TrangThai:           "ChoXacNhan",
		MaDon:               GenerateOrderCode(),
		TongTien:            CartData.TongTien,
		PhuongThucThanhToan: input.PhuongThucThanhToan,
		NgayDatDon:          time.Now(),
	}

	if input.MaGiamGia != "" {
		if err := ApplyDiscount(&Order, input.MaGiamGia); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":  "Mã giảm giá không khả dụng",
				"status": "failed",
			})
			return
		}
	} else {
		Order.ThanhTien = Order.TongTien
	}

	if Order.TongTien < 1000000 {
		Order.PhiVanChuyen = 30000
	}
	tx := configdb.DB.Begin()
	if err := tx.Create(&Order).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "không thể tạo đơn hàng",
			"status": "failed",
		})
		return
	}

	for _, item := range CartData.CartData {
		temp := models.ChiTietDonHang{
			MaDon:   Order.MaDon,
			MaSP:    item.MaSP,
			SoLuong: int(item.SoLuong),
			GiaBan:  item.GiaBan,
		}
		Chitiet = append(Chitiet, temp)
		if err := tx.Create(&temp).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":  "không thể thanh toán sản phẩm",
				"status": "failed",
			})
			return
		}
	}
	tx.Commit()

	var temp = models.Diachi{
		MaDon:  Order.MaDon,
		DiaChi: input.DiaChi,
		GhiChu: input.GhiChu,
	}

	if err := configdb.DB.Create(&temp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "không thể tạo đơn hàng",
			"status": "failed",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
	})
}

// Lấy danh sách đơn hàng của user
// Lấy tất cả đơn hàng của user kèm chi tiết
func GetOrdersByUser(c *gin.Context) {
	userID := c.GetUint("id") // lấy từ session middleware

	var ResponseData []models.GetOrderData

	var orders []models.DonHang
	if err := configdb.DB.Where("nguoi_dung_id = ?", userID).Find(&orders); err.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Không thể lấy danh sách đơn hàng",
			"status": "failed",
		})
		return
	}
	for _, v := range orders {
		var temp models.GetOrderData
		temp.Donhang = v
		if err := configdb.DB.Where("ma_don = ?", v.MaDon).Find(&temp.ChiTiet); err.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":  "Không thể lấy danh sách sản phẩm",
				"status": "failed",
			})
			return
		}
		ResponseData = append(ResponseData, temp)
	}
	c.JSON(http.StatusOK, gin.H{
		"status":     "success",
		"order_data": ResponseData,
	})
}

// Lấy chi tiết đơn hàng
// Body request: { "ma_don": "ORD-20260625-0001" }
func GetOrderByCode(c *gin.Context) {
	orderId := c.Param("id")

	var order models.DonHang
	if err := configdb.DB.Where("ma_don = ?", orderId).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy đơn hàng", "status": "failed"})
		return
	}

	var ChiTiet []models.ChiTietDonHang
	if err := configdb.DB.Where("ma_don = ?", orderId).Find(&ChiTiet).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy đơn hàng", "status": "failed"})
		return
	}

	var Diachi models.Diachi
	if err := configdb.DB.Where("ma_don = ?", orderId).First(&Diachi).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy đơn hàng", "status": "failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"order":    order,
		"chi_tiet": ChiTiet,
		"dia_chi":  Diachi,
	})
}

// Body request: { "status": "DangChuanBi" }
func GetOrdersByStatus(c *gin.Context) {
	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Thiếu dữ liệu", "status": "failed"})
		return
	}

	var orders []models.DonHang
	if err := configdb.DB.Preload("ChiTietDonHang").
		Where("trang_thai = ?", input.Status).
		Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy hóa đơn", "status": "failed"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// Cập nhật trạng thái đơn hàng (ADMIN/STAFF)
// Body request: { "ma_don": "ORD-20260625-0001", "status": "DaHoanThanh" }
func UpdateOrderStatus(c *gin.Context) {
	var input struct {
		MaDon  string `json:"ma_don"`
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Thiếu dữ liệu", "status": "failed"})
		return
	}

	var order models.DonHang
	if err := configdb.DB.Where("ma_don = ?", input.MaDon).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy hóa đơn", "status": "failed"})
		return
	}

	order.TrangThai = input.Status
	if err := configdb.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật trạng thái", "status": "failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cập nhật trạng thái thành công", "order": order})
}

func GenerateOrderCode() string {
	// Lấy ngày hiện tại
	today := time.Now().Format("20060102") // YYYYMMDD

	// Đếm số đơn đã tạo trong ngày
	var count int64
	configdb.DB.Model(&models.DonHang{}).
		Where("DATE(ngay_dat_don) = CURDATE()").
		Count(&count)

	// Tăng số thứ tự
	seq := count + 1

	// Sinh mã đơn
	return fmt.Sprintf("ORD-%s-%04d", today, seq)
}

func ApplyDiscount(order *models.DonHang, code string) error {
	var discount models.MaGiamGia
	if err := configdb.DB.Where("ma_giam_gia = ? AND ngay_bat_dau <= NOW() AND ngay_ket_thuc >= NOW()", code).First(&discount).Error; err != nil {
		return fmt.Errorf("Mã giảm giá không hợp lệ hoặc đã hết hạn")
	}

	var chietKhau float64
	switch discount.Loai {
	case "phan_tram":
		chietKhau = order.TongTien * float64(discount.GiaTri) / 100
	case "truc_tiep":
		chietKhau = float64(discount.GiaTri)
	}

	order.MaGiamGia = code
	order.ChietKhau = chietKhau
	order.ThanhTien = order.TongTien - chietKhau

	return nil
}

func GetDiscount(c *gin.Context) {
	var req struct {
		Code     string  `json:"code"`
		Subtotal float32 `json:"subtotal"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid":   false,
			"message": "Ma Giam Gia khong hop le",
		})
		return
	}

	var discount models.MaGiamGia
	tx := configdb.DB.
		Table("magiamgia").
		Where("ma_giam_gia = ? AND ngay_bat_dau <= NOW() AND ngay_ket_thuc >= NOW()", req.Code).
		First(&discount)
	if tx.Error != nil {
		bool := errors.Is(tx.Error, gorm.ErrRecordNotFound)
		if bool {
			c.JSON(http.StatusBadRequest, gin.H{
				"valid":   false,
				"message": "Ma Giam Gia khong ton tai",
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"valid":   false,
			"message": "Ma Giam Gia khong trong thoi gian su dung",
		})
		return
	}

	var chietKhau float64
	switch discount.Loai {
	case "phan_tram":
		chietKhau = float64(req.Subtotal) * float64(discount.GiaTri) / 100
	case "truc_tiep":
		chietKhau = float64(discount.GiaTri)
	}

	c.JSON(200, gin.H{
		"valid":  true,
		"amount": chietKhau,
	})
}
