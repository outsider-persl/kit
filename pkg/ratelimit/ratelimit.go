// Package ratelimit 提供基于令牌桶的限流器。
package ratelimit

import (
	"sync"
	"time"
)

// Limiter 是一个线程安全的令牌桶限流器。
type Limiter struct {
	rate       float64    // 每秒生成的令牌数
	burst      int        // 桶容量（最大突发令牌数）
	tokens     float64    // 当前令牌数
	lastUpdate time.Time  // 上次填充时间
	mu         sync.Mutex
}

// New 创建一个新的令牌桶限流器。
// rate 为每秒生成的令牌数，burst 为桶的最大容量。
func New(rate float64, burst int) *Limiter {
	if rate <= 0 {
		rate = 1
	}
	if burst < 1 {
		burst = 1
	}
	return &Limiter{
		rate:       rate,
		burst:      burst,
		tokens:     float64(burst),
		lastUpdate: time.Now(),
	}
}

// Allow 判断是否允许一次请求通过。允许则消耗一个令牌。
func (l *Limiter) Allow() bool {
	return l.AllowN(1)
}

// AllowN 判断是否允许 n 个令牌的请求通过。
func (l *Limiter) AllowN(n int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(l.lastUpdate).Seconds()
	l.tokens += elapsed * l.rate
	if l.tokens > float64(l.burst) {
		l.tokens = float64(l.burst)
	}
	l.lastUpdate = now

	if l.tokens >= float64(n) {
		l.tokens -= float64(n)
		return true
	}
	return false
}
