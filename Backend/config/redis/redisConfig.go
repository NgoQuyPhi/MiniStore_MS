package configredis

import (
	"context"

	"github.com/go-redis/redis/v8"
)

var Ctx = context.Background()
var RedisClient *redis.Client

func InitRedis() {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     "127.0.0.1:6379", // hoặc "redis:6379" nếu dùng docker-compose
		Password: "",
		DB:       0,
	})
}
