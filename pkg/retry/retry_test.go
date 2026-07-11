package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDo_SuccessFirstAttempt(t *testing.T) {
	cfg := Config{MaxAttempts: 3, BaseDelay: time.Millisecond}
	err := Do(context.Background(), cfg, func() error { return nil })
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestDo_RetryThenSucceed(t *testing.T) {
	attempts := 0
	cfg := Config{MaxAttempts: 5, BaseDelay: time.Millisecond}
	err := Do(context.Background(), cfg, func() error {
		attempts++
		if attempts < 3 {
			return errors.New("transient error")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestDo_AllAttemptsFail(t *testing.T) {
	cfg := Config{MaxAttempts: 2, BaseDelay: time.Millisecond}
	mockErr := errors.New("always fail")
	err := Do(context.Background(), cfg, func() error { return mockErr })
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDo_ContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := Config{MaxAttempts: 5, BaseDelay: time.Second}
	err := Do(ctx, cfg, func() error { return errors.New("fail") })
	if err == nil {
		t.Fatal("expected context cancel error, got nil")
	}
}

func TestDo_ZeroMaxAttempts(t *testing.T) {
	cfg := Config{MaxAttempts: 0, BaseDelay: time.Millisecond}
	err := Do(context.Background(), cfg, func() error { return errors.New("fail") })
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
