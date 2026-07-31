package main

import (
	authservice "MS-MS/internal/services/auth-service"
	cartservice "MS-MS/internal/services/cart-service"
	orderservice "MS-MS/internal/services/order-service"
	productservice "MS-MS/internal/services/product-service"
	userservice "MS-MS/internal/services/user-service"
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// Proxy chung
func proxy(target string) gin.HandlerFunc {
	return func(c *gin.Context) {
		params := c.Param("id")
		req, err := http.NewRequest(c.Request.Method, target+params, c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "Không thể tạo request"})
			return
		}
		req.Header = c.Request.Header

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "Service không phản hồi"})
			return
		}
		defer resp.Body.Close()

		c.DataFromReader(resp.StatusCode, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Body, nil)
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Không tìm thấy file .env, dùng biến môi trường mặc định")
	}
	// Chạy các service con song song
	go authservice.Start()
	go userservice.Start()
	go productservice.Start()
	go cartservice.Start()
	go orderservice.Start()

	// Gateway chính
	gateway := gin.Default()

	gateway.Static("/images", "C:\\Users\\ngoqu\\Mini-Store_MS\\Backend\\config\\image") // phục vụ ảnh từ thư mục images

	gateway.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5174"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "session_id"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Auth routes
	auth := gateway.Group("/auth")
	{
		auth.POST("/login", proxy("http://localhost:8081/auth/login"))
		auth.POST("/logout", proxy("http://localhost:8081/auth/logout"))
		auth.GET("/check", proxy("http://localhost:8081/auth/check"))
		auth.POST("/register", proxy("http://localhost:8081/auth/register"))

	}

	// User routes
	user := gateway.Group("/user")
	{
		user.GET("/all", proxy("http://localhost:8082/user/all"))
		user.GET("/", proxy("http://localhost:8082/user/"))
		user.PUT("/users", proxy("http://localhost:8082/user/users"))
		user.DELETE("/users", proxy("http://localhost:8082/user/users"))
		user.PUT("/change-password", proxy("http://localhost:8082/user/change-password"))
		user.POST("/register", proxy("http://localhost:8082/user/register"))

	}

	// Product routes
	product := gateway.Group("/product")
	{
		product.GET("/categories", proxy("http://localhost:8083/product/categories"))
		product.GET("/all", proxy("http://localhost:8083/product/all"))
		product.GET("/", proxy("http://localhost:8083/product/"))
		product.POST("/post", proxy("http://localhost:8083/product/post"))
		product.PUT("/upd", proxy("http://localhost:8083/product/upd"))
		product.DELETE("/del", proxy("http://localhost:8083/product/del"))
	}

	// Cart routes
	cart := gateway.Group("/cart")
	{
		cart.GET("/", proxy("http://localhost:8084/cart/"))
		cart.POST("/", proxy("http://localhost:8084/cart/"))
		cart.PUT("/upd", proxy("http://localhost:8084/cart/upd"))
		cart.DELETE("/del", proxy("http://localhost:8084/cart/del"))
		cart.DELETE("/clear", proxy("http://localhost:8084/cart/clear"))
	}

	// Order routes
	order := gateway.Group("/orders")
	{
		order.POST("/", proxy("http://localhost:8085/orders/"))
		order.GET("/by-code/:id", proxy("http://localhost:8085/orders/by-code/"))
		order.GET("/by-user", proxy("http://localhost:8085/orders/by-user"))
		order.GET("/by-status", proxy("http://localhost:8085/orders/by-status"))
		order.POST("/update-status", proxy("http://localhost:8085/orders/update-status"))
		order.POST("/discount/validate", proxy("http://localhost:8085/orders/discount/validate"))
	}

	log.Println("Gateway running at :8090")
	gateway.Run(":8090")
}
