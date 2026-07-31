package routes

import (
	"MS-MS/internal/gateway/middleware"
	"MS-MS/internal/services/order-service/controllers"

	"github.com/gin-gonic/gin"
)

func OrderRoutes(r *gin.Engine) {
	protected := r.Group("/orders")
	protected.POST("/discount/validate", controllers.GetDiscount)

	protected.Use(middleware.SessionMiddleware()) // kiểm tra session từ Redis
	{
		protected.POST("/", controllers.CreateOrder)
		protected.GET("/by-code/:id", controllers.GetOrderByCode)
		protected.GET("/by-user", controllers.GetOrdersByUser)
	}

	authorized := protected.Use(middleware.AuthorizeStaffOrAdmin())
	{
		authorized.GET("/by-status", controllers.GetOrdersByStatus)
		authorized.POST("/update-status", controllers.UpdateOrderStatus)
	}
}
