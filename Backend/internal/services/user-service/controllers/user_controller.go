package controllers

import (
	configdb "MS-MS/config/database"

	auth_models "MS-MS/internal/services/auth-service/models"
	user_models "MS-MS/internal/services/user-service/model"
	"strings"

	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Lấy danh sách user
func GetProfile(c *gin.Context) {
	var user []user_models.User

	if err := configdb.DB.Table("nguoidung").Find(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":  "không thể lấy thông tin khách hàng",
			"status": "failed",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user":   user,
		"status": "success",
	})
}

// Lấy thông tin user theo ID
func GetUser(c *gin.Context) {
	id := c.GetUint("id") // lấy từ middleware
	log.Print("id dang duoc luu trong session :", id)
	var user user_models.User
	if err := configdb.DB.Table("nguoidung").Where("nguoi_dung_id = ?", id).Scan(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":  "User not found",
			"status": "failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user":   user,
		"status": "success",
	})
}

// Cập nhật thông tin user
func UpdateUser(c *gin.Context) {
	id := c.GetUint("id") // lấy từ middleware
	var user user_models.User
	if err := configdb.DB.Table("nguoidung").First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"err": "User not found"})
		return
	}

	var input user_models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "Invalid input"})
		return
	}

	input.CapNhatLuc = time.Now()

	log.Print((input))

	if err := configdb.DB.Table("nguoidung").Where("nguoi_dung_id = ?", id).Updates(&input).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "Thong tin chua duoc thay doi",
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "Thay doi thong tin thanh cong",
	})
}

func ChangePassword(c *gin.Context) {
	id := c.GetUint("id")
	var input struct {
		MatKhauCu  string `json:"mat_khau_cu"`
		MatKhauMoi string `json:"mat_khau_moi"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Thông tin nhập vào không hợp lệ",
			"status": "failed",
		})
		return
	}
	var user auth_models.User

	if err := configdb.DB.Table("nguoidung").First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":  "không thể tìm thấy người dùng hiện tại",
			"status": "failed",
		})
		return
	}
	if user.MatKhau != input.MatKhauCu {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "Mật khẩu hiện tại không khớp với mật khẩu cũ",
			"status": "failed",
		})
		return
	}
	user.MatKhau = input.MatKhauMoi
	if err := configdb.DB.Table("nguoidung").Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Không thể lưu lại mật khẩu mới vui lòng thử lại sau!",
			"status": "failed",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Cập nhật mật khẩu mới thành công", "status": "success"})
}

func Register(c *gin.Context) {
	var input user_models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  err.Error(),
			"status": "failed",
		})
		return
	}

	input.VaiTro = "USER"
	input.TaoLuc, input.CapNhatLuc = time.Now(), time.Now()

	if err := configdb.DB.Create(&input).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			c.JSON(http.StatusConflict, gin.H{
				"error":  "Email đã được sử dụng! Vui lòng đăng kí với email khác!",
				"status": "failed",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Chưa thể đăng kí lúc này! Vui lòng thử lại sau!",
			"status": "failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Đăng ký thành công!",
		"status":  "success",
	})
}
