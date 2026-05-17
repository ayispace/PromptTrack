package middleware

import (
	"fmt"
	"net/http"
	"prompttrack/pkg/redis"
	"time"

	"github.com/gin-gonic/gin"
)

func RateLimitMiddleware(limit int64, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", ip)
		// 原子自增访问次数
		count, err := redis.RedisClient.Incr(ctx, key).Result()
		if err != nil {
			// Redis 异常时可以选择放行或者直接返回错误
			c.Next()
			return
		}
		// 如果是第一次访问，设置过期时间
		if count == 1 {
			err = redis.RedisClient.Expire(ctx, key, window).Err()
			//如果expire失败，删掉这个key，避免过期时间不设置导致的无限增长
			if err != nil {
				redis.RedisClient.Del(ctx, key)
			}
		}
		// 限流阈值
		if count > limit {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests. Please try again later.",
			})
			return
		}
		// 继续处理请求
		c.Next()
	}
}
