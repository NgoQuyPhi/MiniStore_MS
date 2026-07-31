package middleware

import (
	config "MS-MS/config/redis"
	auth_models "MS-MS/internal/services/auth-service/models"

	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

func LoginSetData() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.GetHeader("session_id")
		if sessionID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing session_id"})
			c.Abort()
			return
		}

		val, err := config.RedisClient.Get(config.Ctx, sessionID).Result()
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired session"})
			c.Abort()
			return
		}

		var sessionData auth_models.User
		if err := json.Unmarshal([]byte(val), &sessionData); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse session"})
			c.Abort()
			return
		}
		c.Set("user_id", sessionData.NguoiDungID)
		c.Set("so_dien_thoai", sessionData.SoDienThoai)
		c.Set("role", sessionData.VaiTro)
		c.Next()
	}
}

func TokenValidation(token string) (bool, *auth_models.User, error) {
	// Lấy dữ liệu từ Redis theo session_id
	val, err := config.RedisClient.Get(config.Ctx, token).Result()
	if err == redis.Nil {
		// Không tìm thấy key => token hết hạn hoặc không hợp lệ
		return false, nil, nil
	} else if err != nil {
		// Lỗi khác (ví dụ kết nối Redis)
		return false, nil, err
	}

	// Nếu tồn tại, parse dữ liệu user từ JSON
	var user auth_models.User
	if err := json.Unmarshal([]byte(val), &user); err != nil {
		return false, nil, err
	}

	// Token hợp lệ, trả về thông tin user
	return true, &user, nil
}
func SessionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.GetHeader("session_id")
		if sessionID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing session_id"})
			c.Abort()
			return
		}

		valid, user, err := TokenValidation(sessionID)
		if !valid || err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired session"})
			c.Abort()
			return
		}
		// Gắn userID vào context để controller dùng
		c.Set("id", user.NguoiDungID)
		c.Set("vai_tro", user.VaiTro)
		c.Next()
	}
}

// Middleware kiểm tra quyền STAFF hoặc SHIPPER
func AuthorizeStaffOrAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role") // role lấy từ JWT hoặc session

		if role != "CASHIER" && role != "ADMIN" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Bạn không có quyền truy cập API này",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func AdminOnlyMiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		Vaitro := c.GetString("vai_tro")

		if Vaitro != "ADMIN" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			c.Abort()
			return
		}

		c.Next()
	}
}
