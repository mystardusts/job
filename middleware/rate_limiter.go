package middleware

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter 限流器结构体
type RateLimiter struct {
	mu            sync.Mutex
	requestCounts map[string][]time.Time
	maxRequests   int
	duration      time.Duration
}

// NewRateLimiter 创建新的限流器
func NewRateLimiter() *RateLimiter {
	// 从环境变量获取限流配置
	maxRequestsStr := os.Getenv("RATE_LIMIT_REQUESTS")
	durationStr := os.Getenv("RATE_LIMIT_DURATION")

	// 设置默认值
	maxRequests := 100 // 默认每分钟100个请求
	duration := 60     // 默认60秒

	// 解析环境变量
	if maxRequestsStr != "" {
		if parsed, err := strconv.Atoi(maxRequestsStr); err == nil && parsed > 0 {
			maxRequests = parsed
		}
	}

	if durationStr != "" {
		if parsed, err := strconv.Atoi(durationStr); err == nil && parsed > 0 {
			duration = parsed
		}
	}

	log.Printf("限流器配置: 最大请求数=%d, 时间窗口=%d秒", maxRequests, duration)

	return &RateLimiter{
		requestCounts: make(map[string][]time.Time),
		maxRequests:   maxRequests,
		duration:      time.Duration(duration) * time.Second,
	}
}

// RateLimiterMiddleware 限流中间件
func (rl *RateLimiter) RateLimiterMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取客户端IP作为限流键
		clientIP := c.ClientIP()

		rl.mu.Lock()
		defer rl.mu.Unlock()

		// 获取当前时间
		now := time.Now()

		// 清理过期的请求记录
		if times, exists := rl.requestCounts[clientIP]; exists {
			var validTimes []time.Time
			for _, t := range times {
				if now.Sub(t) < rl.duration {
					validTimes = append(validTimes, t)
				}
			}
			rl.requestCounts[clientIP] = validTimes
		}

		// 检查请求数量是否超过限制
		currentCount := len(rl.requestCounts[clientIP])
		if currentCount >= rl.maxRequests {
			log.Printf("限流触发: IP=%s, 当前请求数=%d, 最大限制=%d", clientIP, currentCount, rl.maxRequests)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"retry_after": rl.duration.Seconds(),
			})
			c.Abort()
			return
		}

		// 记录新的请求
		rl.requestCounts[clientIP] = append(rl.requestCounts[clientIP], now)

		// 添加响应头
		c.Header("X-RateLimit-Limit", strconv.Itoa(rl.maxRequests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(rl.maxRequests-len(rl.requestCounts[clientIP])))

		c.Next()
	}
}