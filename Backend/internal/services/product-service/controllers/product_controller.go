package controllers

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	product_models "MS-MS/internal/services/product-service/models"

	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Lấy danh sách sản phẩm
func GetAllProducts(c *gin.Context) {
	var products []product_models.SanPham

	// Thử lấy từ Redis trước
	data, err := configredis.RedisClient.Get(configredis.Ctx, "homepage:products").Result()
	if err == nil && data != "" {
		// Redis có dữ liệu → parse JSON
		if err := json.Unmarshal([]byte(data), &products); err == nil {
			c.JSON(http.StatusOK, gin.H{
				"status":   "success",
				"products": products,
			})
			return
		}
	}

	// Nếu Redis không có hoặc parse lỗi → lấy từ DB
	if err := configdb.DB.Table("sanpham").Select("sanpham.*, anhsanpham.image").
		Joins("LEFT JOIN anhsanpham ON sanpham.ma_sp = anhsanpham.ma_sp").
		Where("anhsanpham.is_active = ? and sanpham.trang_thai = ?", "YES", "DangBan").
		Order("ma_sp ASC").
		Scan(&products).
		Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "Khong the lay danh sach san pham"})
		return
	}

	// Cache lại vào Redis
	redisData, _ := json.Marshal(products)
	configredis.RedisClient.Set(configredis.Ctx, "homepage:products", redisData, time.Hour*6)

	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"products": products,
	})
}

func RefreshProductsCache() error {
	var products []product_models.SanPham

	// Lấy toàn bộ sản phẩm từ DB
	if err := configdb.DB.Table("san_pham").Find(&products).Error; err != nil {
		return fmt.Errorf("Khong the lay danh sach san pham: %v", err)
	}

	// Serialize sang JSON
	redisData, err := json.Marshal(products)
	if err != nil {
		return fmt.Errorf("Khong the marshal san pham: %v", err)
	}

	// Ghi đè lại vào Redis với TTL
	if err := configredis.RedisClient.Set(configredis.Ctx, "homepage:products", redisData, time.Hour*6).Err(); err != nil {
		return fmt.Errorf("Khong the cap nhat cache Redis: %v", err)
	}

	return nil
}

// Lấy chi tiết sản phẩm theo ID
func GetProductWithFallback(c *gin.Context) {
	var req struct {
		Ma_SP string `json:"ma_sp"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "Invalid request body"})
		return
	}

	var products []product_models.SanPham

	// Thử lấy từ Redis
	data, err := configredis.RedisClient.Get(configredis.Ctx, "homepage:products").Result()
	if err == nil && data != "" {
		if err := json.Unmarshal([]byte(data), &products); err == nil {
			// Tìm sản phẩm trong cache
			for _, p := range products {
				if p.MaSP == req.Ma_SP {
					c.JSON(http.StatusOK, p)
					return
				}
			}
		}
	}

	// Nếu không tìm thấy trong Redis → fallback sang DB
	var product product_models.SanPham
	if err := configdb.DB.Table("sanpham").
		Where("ma_sp = ?", req.Ma_SP).
		First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"err": "San pham khong ton tai"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"err": "Loi khi truy van san pham"})
		return
	}

	// Refresh lại cache toàn bộ danh sách sản phẩm
	if err := RefreshProductsCache(); err != nil {
		log.Println("Loi refresh cache:", err)
	}

	// Trả về sản phẩm từ DB
	c.JSON(http.StatusOK, product)
}

func GetAllCategories(c *gin.Context) {
	var categories []product_models.DanhMuc

	if err := configdb.DB.Table("danhmuc").Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "Khong the lay danh sach danh muc"})
		return
	}

	c.JSON(http.StatusOK, categories)
}
