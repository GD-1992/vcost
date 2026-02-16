package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"vcost/api/dto"
	"vcost/errno"
)

// RateLimiter 请求频率限制器
type RateLimiter struct {
	ips    map[string][]time.Time
	mutex  sync.RWMutex
	rate   int           // 每分钟允许的请求数
	window time.Duration // 时间窗口
}

// NewRateLimiter 创建新的速率限制器
func NewRateLimiter(rate int) *RateLimiter {
	limiter := &RateLimiter{
		ips:    make(map[string][]time.Time),
		rate:   rate,
		window: time.Minute,
	}

	// 启动定期清理过期记录的 goroutine
	go limiter.cleanupExpired()

	return limiter
}

// AddRequest 记录请求
func (r *RateLimiter) AddRequest(ip string) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	now := time.Now()

	// 清理过期的请求记录
	r.cleanupIP(ip, now)

	// 检查是否超过限制
	if len(r.ips[ip]) >= r.rate {
		return false
	}

	// 添加新的请求记录
	r.ips[ip] = append(r.ips[ip], now)
	return true
}

// cleanupIP 清理指定IP的过期请求记录
func (r *RateLimiter) cleanupIP(ip string, now time.Time) {
	if times, exists := r.ips[ip]; exists {
		var validTimes []time.Time
		for _, t := range times {
			if now.Sub(t) < r.window {
				validTimes = append(validTimes, t)
			}
		}

		if len(validTimes) > 0 {
			r.ips[ip] = validTimes
		} else {
			delete(r.ips, ip)
		}
	}
}

// cleanupExpired 定期清理所有过期的请求记录
func (r *RateLimiter) cleanupExpired() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		<-ticker.C

		r.mutex.Lock()
		now := time.Now()

		for ip := range r.ips {
			r.cleanupIP(ip, now)
		}

		r.mutex.Unlock()
	}
}

// RateLimitMiddleware 请求频率限制中间件
func RateLimitMiddleware(rate int) gin.HandlerFunc {
	limiter := NewRateLimiter(rate)

	return func(c *gin.Context) {
		// 获取客户端IP
		ip := c.ClientIP()

		// 检查请求频率
		if !limiter.AddRequest(ip) {
			c.JSON(http.StatusTooManyRequests, dto.Response{
				Code: errno.BusinessError,
				Msg:  "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// APIRateLimit 针对API的速率限制中间件（默认每分钟60次请求）
func APIRateLimit() gin.HandlerFunc {
	return RateLimitMiddleware(60)
}

// LoginRateLimit 针对登录接口的速率限制中间件（默认每分钟10次请求）
func LoginRateLimit() gin.HandlerFunc {
	return RateLimitMiddleware(10)
}
