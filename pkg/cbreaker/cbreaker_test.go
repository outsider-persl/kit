package cbreaker

import (
	"testing"
	"time"
)

func TestBreaker_ClosedToOpen(t *testing.T) {
	b := New(3, time.Second)
	if b.State() != StateClosed {
		t.Fatal("expected StateClosed initially")
	}
	// 连续 3 次失败应打开熔断
	b.Failure()
	b.Failure()
	if !b.Allow() {
		t.Fatal("expected Allow() true before threshold reached")
	}
	b.Failure()
	if b.State() != StateOpen {
		t.Fatal("expected StateOpen after threshold reached")
	}
	if b.Allow() {
		t.Fatal("expected Allow() false when open")
	}
}

func TestBreaker_HalfOpenRecovery(t *testing.T) {
	b := New(1, 50*time.Millisecond)
	b.Failure() // 打开熔断
	if b.State() != StateOpen {
		t.Fatal("expected StateOpen")
	}
	// 等待冷却
	time.Sleep(60 * time.Millisecond)
	if !b.Allow() {
		t.Fatal("expected Allow() true in half-open")
	}
	if b.State() != StateHalfOpen {
		t.Fatal("expected StateHalfOpen after timeout")
	}
	// 成功调用 Success 应恢复到 Closed
	b.Success()
	if b.State() != StateClosed {
		t.Fatal("expected StateClosed after Success")
	}
}

func TestBreaker_DefaultThreshold(t *testing.T) {
	b := New(0, time.Second)
	b.Failure()
	if b.State() != StateOpen {
		t.Fatal("expected StateOpen with default threshold=1")
	}
}
