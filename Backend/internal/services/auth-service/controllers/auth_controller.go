package controllers

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	"MS-MS/internal/gateway/middleware"
	auth_models "MS-MS/internal/services/auth-service/models"

	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Login(c *gin.Context) {
	var input auth_models.LoginForm
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "Invalid input", "status": "failed"})
		return
	}

	var user auth_models.User
	tx := configdb.DB.Table("nguoidung").
		Where("email = ?", input.Email).
		First(&user)

	if tx.Error != nil {
		if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			c.JSON(401, gin.H{
				"error":  "Email không tồn tại!",
				"status": "failed",
			})
			return
		}

		c.JSON(401, gin.H{
			"error":  tx.Error,
			"status": "failed",
		})
		return
	}

	if user.TrangThai == "DaKhoa" {
		c.JSON(401, gin.H{"error": "Tài Khoản của bạn đã bị khóa! Vui lòng thử lại sau.", "status": "failed"})
		return
	}

	if !CheckPass(input.Password, user.MatKhau) {
		c.JSON(401, gin.H{"error": "Sai Mật Khẩu", "status": "failed"})
		return
	}

	sessionID := "sess_" + time.Now().Format("20060102150405")

	sessionData := user

	data, _ := json.Marshal(sessionData)

	configredis.RedisClient.Set(configredis.Ctx, sessionID, data, time.Hour)

	c.JSON(http.StatusOK, gin.H{"status": "success", "session_id": sessionID})
}

func Logout(c *gin.Context) {
	sessionID := c.GetHeader("session_id")
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing session_id", "status": "failed"})
		return
	}

	// Xóa session khỏi Redis
	err := configredis.RedisClient.Del(configredis.Ctx, sessionID).Err()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err, "status": "failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Logged out"})
}

func Register(c *gin.Context) {
	var input struct {
		HoTen       string `json:"name"`
		Email       string `json:"email"`
		Password    string `json:"password"`
		SoDienThoai string `json:"sodienthoai"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Hash mật khẩu

	user := auth_models.User{
		HoTen:       input.HoTen,
		Email:       input.Email,
		MatKhau:     input.Password,
		SoDienThoai: input.SoDienThoai,
		VaiTro:      "USER", // mặc định USER
	}

	if err := configdb.DB.Table("nguoidung").Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "user_id": user.NguoiDungID})
}

func CheckAuthStatus(c *gin.Context) {
	sessionID := c.GetHeader("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "không tìm thấy session_id",
			"status": "failed",
		})
		return
	}

	valid, _, err := middleware.TokenValidation(sessionID)
	if !valid || err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":  "dữ liệu không hợp lệ hoặc đã quá hạn",
			"status": "failed",
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "success",
	})
}

func CheckPass(InputPass, TruePass string) bool {
	if InputPass == TruePass {
		return true
	} else {
		return false
	}
}
