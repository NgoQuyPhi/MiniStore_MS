package orderservice

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	"MS-MS/internal/services/order-service/routes"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func Start() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Không tìm thấy file .env, dùng biến môi trường hệ thống")
	}

	configdb.ConnectDatabase()
	configredis.InitRedis()

	r := gin.Default()
	routes.OrderRoutes(r)

	r.Run(":8085") // order-service chạy port riêng
}
