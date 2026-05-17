package main

import (
	"log"
	"prompttrack/internal/api"
	"prompttrack/internal/middleware"
	"prompttrack/pkg/db"
	"prompttrack/pkg/redis"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func main() {
	log.Println("启动服务...")
	var err error

	initConfig()

	for i := 0; i < 3; i++ {
		err = db.InitDB()
		if err == nil {
			log.Println("连接成功!")
			break
		}
		log.Printf("第 %d 次连接失败: %v\n", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("连接失败超过三次，程序退出: %v", err)
	}
	db.MigrateDB()
	redis.InitRedis()

	log.Println("启动Gin服务...")
	r := gin.Default()

	// health check
	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong")
	})

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		prompts := v1.Group("/prompts")
		prompts.Use(middleware.RateLimitMiddleware(10, time.Minute)) // 每分钟限制10次请求
		{
			prompts.POST("", api.CreatePromptHandler)
			prompts.GET("", api.ListPromptsHandler)
			prompts.GET("/:id", api.GetPromptHandler)
			prompts.PATCH("/:id", api.UpdatePromptHandler)
			prompts.DELETE("/:id", api.DeletePromptHandler)
		}
	}

	log.Println("Gin服务准备启动，监听在8080端口")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("启动服务失败: %v", err)
	}
}

func initConfig() {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
}
