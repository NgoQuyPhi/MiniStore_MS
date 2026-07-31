package controllers

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	"MS-MS/internal/services/cart-service/models"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Xem giỏ hàng của user
func GetCart(c *gin.Context) {
	ID := c.GetUint("id") // lấy từ middleware session
	redisKey := fmt.Sprint(ID)
	var cartItem []models.CartItem
	var cartData models.Cart
	// lay du lieu tu server redis truoc
	data, err := configredis.RedisClient.Get(configredis.Ctx, redisKey).Result()
	if err != nil {
		if err == redis.Nil {
			// Key không tồn tại trong Redis → lấy từ DB
			err = configdb.DB.Table("giohang").
				Select("ma_sp", "so_luong", "gia_ban").
				Where("nguoi_dung_id = ?", ID).
				Scan(&cartItem).
				Error

			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"error":  "không thể lấy dữ liệu giỏ hàng",
					"status": "failed",
				})
				return
			}
			cartData.CartData = cartItem
			redisData, _ := json.Marshal(cartData)
			configredis.RedisClient.Set(configredis.Ctx, redisKey, redisData, time.Hour*1)
		} else {
			// Lỗi kết nối Redis hoặc lỗi khác
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":  "lỗi kết nối redis",
				"status": "failed",
			})
			return
		}
	} else {
		// Redis có dữ liệu → parse JSON
		err := json.Unmarshal([]byte(data), &cartData)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":  "không thể mã hóa dữ liệu",
				"status": "failed",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"cartData": cartData.CartData,
		"status":   "success",
	})
}

type AddToCartRequest struct {
	MaSP string `json:"ma_sp"`
}

// Thêm sản phẩm vào giỏ
func AddToCart(c *gin.Context) {
	userID := c.GetUint("id")

	// Nhận body request
	var req struct {
		Ma_SP string `json:"ma_sp"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "Invalid request body"})
		return
	}

	// Kiểm tra sản phẩm có tồn tại trong bảng san_pham
	var product models.SanPham
	if err := configdb.DB.Table("sanpham").
		Where("ma_sp = ?", req.Ma_SP).
		First(&product).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"err": "San pham khong ton tai"})
		return
	}

	// Kiểm tra sản phẩm đã có trong giỏ hàng chưa
	var cartItem models.CartItemToAdd
	tx := configdb.DB.Table("giohang").
		Where("nguoi_dung_id = ? AND ma_sp = ?", userID, req.Ma_SP).
		First(&cartItem)

	if tx.Error != nil {
		// bool kiem tra xem san pham da co trong gio hang chua
		bool := errors.Is(tx.Error, gorm.ErrRecordNotFound)
		if bool {
			temp := models.CartItem{
				MaSP:    req.Ma_SP,
				SoLuong: 1,
				GiaBan:  product.GiaBan,
			}
			// Chưa có → thêm mới
			newItem := models.CartItemToAdd{
				NguoiDungID: userID,
				CartItem:    temp,
			}
			if err := configdb.DB.Table("giohang").Create(&newItem).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"err": "Khong the them vao gio hang"})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"err": "Loi khi truy van gio hang"})
			return
		}
	} else {
		// Đã có → tăng số lượng thêm 1
		cartItem.SoLuong += 1
		if err := configdb.DB.Table("giohang").
			Where("nguoi_dung_id = ? AND ma_sp = ?", userID, req.Ma_SP).
			Update("so_luong", cartItem.SoLuong).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"err": "Khong the cap nhat so luong"})
			return
		}
	}

	// Lấy lại toàn bộ giỏ hàng để đồng bộ Redis
	redisKey := fmt.Sprint(userID)

	if err := RedisUpdateCartData(userID, redisKey); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"err": "khong the dong bo du lieu voi redis",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Cap nhat gio hang thanh cong",
	})
}

// Cập nhật số lượng sản phẩm
func UpdateCartItem(c *gin.Context) {
	userID := c.GetUint("id")
	//kieu du lieu cua ham
	type UpdateCartItemReq struct {
		MaSP    string `json:"ma_sp"`
		SoLuong int    `json:"so_luong"`
	}
	var req UpdateCartItemReq
	//nhan du lieu tu frontend
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "Invalid request body",
		})
		return
	}
	//cap nhat du lieu vao database
	//kiem tra xem so luong co = 0 hay khong
	var flagToDelete int
	configdb.DB.Table("giohang").Where("nguoi_dung_id = ? AND ma_sp = ?", userID, req.MaSP).Select("so_luong").Scan(&flagToDelete)
	if (flagToDelete + req.SoLuong) == 0 {
		if err := configdb.DB.Table("giohang").
			Where("nguoi_dung_id = ? AND ma_sp = ?", userID, req.MaSP).
			Delete(nil).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"err": "Khong the cap nhat so luong"})
			return
		}
	} else {
		if err := configdb.DB.Table("giohang").
			Where("nguoi_dung_id = ? AND ma_sp = ?", userID, req.MaSP).
			Update("so_luong", gorm.Expr("so_luong + ?", req.SoLuong)).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"err": "Khong the cap nhat so luong"})
			return
		}
	}

	//chinh sua key redis
	redisKey := fmt.Sprint(userID)
	// update du lieu vao redis
	if err := RedisUpdateCartData(userID, redisKey); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"err": "khong the dong bo du lieu voi redis",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Cap nhat gio hang thanh cong",
	})
}

// Xóa sản phẩm khỏi giỏ
func DeleteCartItem(c *gin.Context) {
	userID := c.GetUint("id")

	type DeleteCartItemReq struct {
		MaSP string `json:"ma_sp"`
	}

	var req DeleteCartItemReq

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "Invalid request body",
		})
		return
	}
	if err := configdb.DB.Table("giohang").
		Where("nguoi_dung_id = ? AND ma_sp = ?", userID, req.MaSP).
		Delete(nil).
		Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "co loi xay ra khi xoa san pham"})
		return
	}
	redisKey := fmt.Sprint(userID)
	// update du lieu vao redis
	if err := RedisUpdateCartData(userID, redisKey); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"err": "khong the dong bo du lieu voi redis",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Cap nhat gio hang thanh cong",
	})

}

func RedisUpdateCartData(userID uint, redisKey string) error {
	var cartItem []models.CartItem
	var cartData models.Cart
	err := configdb.DB.Table("giohang").
		Select("ma_sp", "so_luong", "gia_ban").
		Where("nguoi_dung_id = ?", userID).
		Scan(&cartItem).
		Error

	if err == nil {
		cartData.CartData = cartItem
		redisData, _ := json.Marshal(cartData)
		configredis.RedisClient.Set(configredis.Ctx, redisKey, redisData, time.Hour*1)
	}

	return err

}

func ClearCart(c *gin.Context) {
	userID := c.GetUint("id")

	if err := configdb.DB.Table("giohang").
		Where("nguoi_dung_id = ?", userID).
		Delete(nil).
		Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "có lỗi khi xóa giỏ hàng",
			"status": "failed",
		})
		return
	}

	redisKey := fmt.Sprint(userID)
	// update du lieu vao redis
	if err := RedisUpdateCartData(userID, redisKey); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error":  "không thể lưu giỏ hàng vào redis",
			"status": "failed",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Cap nhat gio hang thanh cong",
	})

}
