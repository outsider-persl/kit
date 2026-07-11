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
	time.Sleep(60 * time.Millisecond)
	if !b.Allow() {
		t.Fatal("expected Allow() true in half-open")
	}
	if b.State() != StateHalfOpen {
		t.Fatal("expected StateHalfOpen after timeout")
	}
	// 半开状态需要连续 successThreshold 次成功
	b.Success()
	if b.State() != StateHalfOpen {
		t.Fatal("expected still HalfOpen after first success")
	}
	b.Success()
	if b.State() != StateClosed {
		t.Fatal("expected StateClosed after successThreshold successes")
	}
}

func TestBreaker_HalfOpenFailure(t *testing.T) {
	b := New(1, 30*time.Millisecond)
	b.Failure()
	time.Sleep(40 * time.Millisecond)
	b.Allow() // 进入半开
	b.Failure() // 半开状态下失败 → 重新打开
	if b.State() != StateOpen {
		t.Fatal("expected back to StateOpen after half-open failure")
	}
}

func TestBreaker_DefaultThreshold(t *testing.T) {
	b := New(0, time.Second)
	b.Failure()
	if b.State() != StateOpen {
		t.Fatal("expected StateOpen with default threshold=1")
	}
}
