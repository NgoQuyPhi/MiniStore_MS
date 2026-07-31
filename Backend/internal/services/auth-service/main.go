package authservice

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	"MS-MS/internal/services/auth-service/routes"
	"log"

	"github.com/joho/godotenv"
)

func Start() {

	// Load file .env
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Không tìm thấy file .env, dùng biến môi trường hệ thống")
	}
	configdb.ConnectDatabase()
	configredis.InitRedis()

	// Route auth không cần middleware
	r := routes.AuthRoutes()

	r.Run(":8081")

}
