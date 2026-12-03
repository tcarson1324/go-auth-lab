package ratelimit

import (
	"sync"
	"time"
)

type AttemptRecord struct {
	Count       int
	WindowStart time.Time
}

type RateLimiter struct {
	mutex    sync.Mutex
	attempts map[string]AttemptRecord
}

func (rl *RateLimiter) AllowAttempt(ip string) bool {

	rl.mutex.Lock()
	defer rl.mutex.Unlock()
	attempt, exists := rl.attempts[ip]
	if !exists {
		newAttempt := AttemptRecord{
			Count:       1,
			WindowStart: time.Now(),
		}
		rl.attempts[ip] = newAttempt
		return true
	}
	if time.Since(attempt.WindowStart) >= 60*time.Second {
		newAttempt := AttemptRecord{
			Count:       1,
			WindowStart: time.Now(),
		}
		rl.attempts[ip] = newAttempt
		return true
	}
	if attempt.Count < 5 {
		attempt.Count++
		rl.attempts[ip] = attempt
		return true
	}

	return false
}

func NewRateLimiter() *RateLimiter {
	attempts := make(map[string]AttemptRecord)
	rateLimiter := RateLimiter{
		attempts: attempts,
	}
	return &rateLimiter
}
