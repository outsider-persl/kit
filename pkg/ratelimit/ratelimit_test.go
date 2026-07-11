package ratelimit

import (
	"testing"
	"time"
)

func TestLimiter_AllowWithinBurst(t *testing.T) {
	l := New(10, 5)
	for i := 0; i < 5; i++ {
		if !l.Allow() {
			t.Fatalf("attempt %d: expected Allow() = true", i+1)
		}
	}
	if l.Allow() {
		t.Fatal("expected Allow() = false after burst exhausted")
	}
}

func TestLimiter_AllowN(t *testing.T) {
	l := New(10, 10)
	if !l.AllowN(10) {
		t.Fatal("expected AllowN(10) = true for full bucket")
	}
	if l.AllowN(1) {
		t.Fatal("expected AllowN(1) = false after bucket exhausted")
	}
}

func TestLimiter_Refill(t *testing.T) {
	l := New(100, 100)
	// 耗尽所有令牌
	if !l.AllowN(100) {
		t.Fatal("expected initial burst to pass")
	}
	if l.Allow() {
		t.Fatal("expected Allow() false after burst")
	}
	// 等待令牌补充
	time.Sleep(110 * time.Millisecond)
	if !l.Allow() {
		t.Fatal("expected Allow() true after refill")
	}
}

func TestLimiter_ZeroBurst(t *testing.T) {
	l := New(10, 0)
	if !l.AllowN(1) {
		t.Fatal("expected AllowN(1) = true with default burst=1")
	}
}
