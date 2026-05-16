package redis

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

var RedisClient *redis.Client

func InitRedis() {

	host := viper.GetString("REDIS_HOST")
	if host == "" {
		host = "localhost"
	}
	port := viper.GetString("REDIS_PORT")
	if port == "" {
		port = "6379"
	}
	password := viper.GetString("REDIS_PASSWORD")
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     host + ":" + port,
		Password: password,
		DB:       0,
	})

	if err := RedisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Connected to Redis successfully")
}
