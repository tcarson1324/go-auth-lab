package ratelimit

import (
	"testing"
	"time"
)

func TestRateLimiterRejectsSixthAttempt(t *testing.T) {
	limiter := NewRateLimiter()
	ip := "111.222.333"
	for i := 0; i < 5; i++ {
		ok := limiter.AllowAttempt(ip)
		if !ok {
			t.Fatalf("expected attempt %d for IP %s to succeed", i+1, ip)
		}
	}
	ok := limiter.AllowAttempt(ip)
	if ok {
		t.Errorf("expected sixth attempt for IP %s to be rejected", ip)
	}
}

func TestRateLimiterResetsExpiredWindow(t *testing.T) {
	limiter := NewRateLimiter()
	ip := "111.222.333"
	expired := time.Now().Add(-61 * time.Second)
	limiter.attempts[ip] = AttemptRecord{
		Count:       5,
		WindowStart: expired,
	}

	if !limiter.AllowAttempt(ip) {
		t.Fatal("expected attempt after expired window to succeed")
	}
	if got := limiter.attempts[ip].Count; got != 1 {
		t.Errorf("expected count to reset to 1, got %d", got)
	}
	if startTime := limiter.attempts[ip].WindowStart; !startTime.After(expired) {
		t.Errorf("expected window start to reset, got %v", startTime)
	}
}

func TestRateLimiterIndependentIPs(t *testing.T) {
	limiter := NewRateLimiter()
	ip1 := "111.222.333"
	ip2 := "111.333.777"
	for i := 0; i < 5; i++ {
		ok := limiter.AllowAttempt(ip1)
		if !ok {
			t.Fatalf("expected attempt %d for IP A (%s) to succeed", i+1, ip1)
		}
	}
	ok := limiter.AllowAttempt(ip1)
	if ok {
		t.Errorf("expected sixth attempt for IP A (%s) to be rejected", ip1)
	}
	if count := limiter.attempts[ip1].Count; count != 5 {
		t.Errorf("expected IP A (%s) count to remain at 5 after rejection, got %d", ip1, count)
	}
	ok = limiter.AllowAttempt(ip2)
	if !ok {
		t.Fatalf("expected first attempt for IP B (%s) to succeed", ip2)
	}
	if count := limiter.attempts[ip2].Count; count != 1 {
		t.Errorf("expected IP B (%s) to have a count of 1, got %d", ip2, count)
	}
}
