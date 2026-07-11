// Package retry 提供指数退避重试机制。
package retry

import (
	"context"
	"fmt"
	"time"
)

// Config 定义重试策略的配置参数。
type Config struct {
	MaxAttempts int           // 最大重试次数（包含首次调用），至少为 1
	BaseDelay   time.Duration // 初始等待时间
	MaxDelay    time.Duration // 最大等待时间上限
}

// Do 按指数退避策略反复执行 fn，直到成功或上下文取消。
// 首次调用不计入延迟；每次失败后等待 BaseDelay * 2^(attempt-2)。
func Do(ctx context.Context, cfg Config, fn func() error) error {
	if cfg.MaxAttempts < 1 {
		cfg.MaxAttempts = 1
	}
	if cfg.BaseDelay <= 0 {
		cfg.BaseDelay = 100 * time.Millisecond
	}

	var lastErr error
	for i := 0; i < cfg.MaxAttempts; i++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("retry canceled: %w", ctx.Err())
		default:
		}

		if err := fn(); err != nil {
			lastErr = err
			if i == cfg.MaxAttempts-1 {
				break
			}
			delay := backoff(cfg, i)
			time.Sleep(delay)
			continue
		}
		return nil
	}
	return fmt.Errorf("all %d attempts failed: %w", cfg.MaxAttempts, lastErr)
}

// backoff 计算第 attempt 次失败后的等待时间。
func backoff(cfg Config, attempt int) time.Duration {
	shift := attempt
	if shift > 30 {
		shift = 30 // 防止溢出
	}
	d := cfg.BaseDelay * time.Duration(1<<shift)
	if d > cfg.MaxDelay && cfg.MaxDelay > 0 {
		d = cfg.MaxDelay
	}
	return d
}

// Option 是 DoWithOptions 的可选配置项。
type Option func(*Config)

// WithMaxAttempts 设置最大重试次数。
func WithMaxAttempts(n int) Option {
	return func(c *Config) { c.MaxAttempts = n }
}

// WithBaseDelay 设置初始等待时间。
func WithBaseDelay(d time.Duration) Option {
	return func(c *Config) { c.BaseDelay = d }
}

// DoWithOptions 使用函数式选项模式配置重试策略。
func DoWithOptions(ctx context.Context, fn func() error, opts ...Option) error {
	cfg := Config{MaxAttempts: 3, BaseDelay: 100 * time.Millisecond}
	for _, o := range opts {
		o(&cfg)
	}
	return Do(ctx, cfg, fn)
}
