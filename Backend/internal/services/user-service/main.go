package userservice

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	"MS-MS/internal/services/user-service/routes"
	"log"

	"github.com/joho/godotenv"
)

func Start() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Không tìm thấy file .env, dùng biến môi trường hệ thống")
	}

	configdb.ConnectDatabase()
	configredis.InitRedis()

	r := routes.UserRoutes()

	r.Run(":8082") // user-service chạy port riêng
}
