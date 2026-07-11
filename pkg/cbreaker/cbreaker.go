// Package cbreaker 提供熔断器模式的实现。
package cbreaker

import (
	"errors"
	"sync"
	"time"
)

// State 表示熔断器的当前状态。
type State int

const (
	StateClosed   State = iota // 正常，允许请求通过
	StateOpen                   // 熔断打开，拒绝请求
	StateHalfOpen               // 半开，探测性放行
)

// ErrCircuitOpen 在熔断器打开时返回。
var ErrCircuitOpen = errors.New("cbreaker: circuit is open")

// Breaker 是一个线程安全的熔断器。
type Breaker struct {
	failureThreshold int           // 连续失败次数阈值
	timeout          time.Duration // 从 Open 到 HalfOpen 的冷却时间
	failures         int
	state            State
	lastFailure      time.Time
	mu               sync.Mutex
}

// New 创建一个熔断器。threshold 为触发熔断的连续失败次数，timeout 为冷却时间。
func New(threshold int, timeout time.Duration) *Breaker {
	if threshold < 1 {
		threshold = 1
	}
	return &Breaker{
		failureThreshold: threshold,
		timeout:          timeout,
		state:            StateClosed,
	}
}

// State 返回当前状态。
func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state
}

// Allow 判断当前是否允许请求通过。
func (b *Breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	switch b.state {
	case StateClosed:
		return true
	case StateOpen:
		if time.Since(b.lastFailure) > b.timeout {
			b.state = StateHalfOpen
			return true
		}
		return false
	case StateHalfOpen:
		return true
	default:
		return false
	}
}

// Success 在请求成功时调用，重置熔断器到 Closed 状态。
func (b *Breaker) Success() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.state = StateClosed
}

// Failure 在请求失败时调用。若连续失败达到阈值，打开熔断器。
func (b *Breaker) Failure() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.failures++
	b.lastFailure = time.Now()

	if b.failures >= b.failureThreshold {
		b.state = StateOpen
	}
}
