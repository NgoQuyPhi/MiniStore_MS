package admin_routes

import (
	admin_controllers "MS-MS/internal/services/admin-service/controllers"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func AdminRoute() *gin.Engine {

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	admin := r.Group("/admin")

	{
		admin.GET("/dashboard-summary", admin_controllers.DashboardSummary)
		admin.GET("/product", admin_controllers.GetAllProduct)
		admin.GET("/order", admin_controllers.GetAllOrder)
		admin.GET("/order/:ma_don", admin_controllers.GetOrderByCode)
		admin.GET("/user", admin_controllers.GetAllUser)
		admin.GET("/order-detail/:ma_don", admin_controllers.GetOrderDetailByCode)

		admin.POST("/product", admin_controllers.CreateProducts)
		admin.POST("/login", admin_controllers.AdminLogin)
		admin.POST("/daily-revenue", admin_controllers.GetDailyRevenue)
		admin.POST("/month-revenue", admin_controllers.GetMonthRevenue)
		admin.POST("/year-revenue", admin_controllers.GetYearRevenue)

		admin.PUT("/user", admin_controllers.LockUser)
		admin.PUT("/order", admin_controllers.ChangeOrderStatus)
		admin.PUT("/product", admin_controllers.UpdateProduct)
		admin.PUT("/order-paymethod", admin_controllers.ChangeOrderPayMethod)

		admin.DELETE("/product", admin_controllers.DeleteProduct)
		admin.DELETE("/order", admin_controllers.DeleteOrder)

	}

	cashier := r.Group("/cashier")

	{
		cashier.POST("/get-discount", admin_controllers.CashierGetDiscount)
		cashier.POST("/create-order", admin_controllers.CashierCreateOrder)
	}

	return r
}
