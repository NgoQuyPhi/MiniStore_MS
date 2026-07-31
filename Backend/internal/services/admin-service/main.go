package main

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	admin_routes "MS-MS/internal/services/admin-service/routes"
	"log"

	"github.com/joho/godotenv"
)

func main() {

	// Load file .env
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Không tìm thấy file .env, dùng biến môi trường hệ thống")
	}
	configdb.ConnectDatabase()
	configredis.InitRedis()

	// Route auth không cần middleware
	r := admin_routes.AdminRoute()

	r.Run(":9090")

}
