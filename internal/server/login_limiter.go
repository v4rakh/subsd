package server

import (
	"sync"
	"time"
)

const (
	loginBurst  = 10              // failed logins allowed at once
	loginRefill = 6 * time.Second // one more allowed per interval
)

// loginLimiter throttles failed logins globally, so guessing the shared token
// takes ages. Global rather than per IP: behind a proxy all clients share one
// IP, and existing sessions keep working while it is exhausted.
// The zero value is ready to use.
type loginLimiter struct {
	mu     sync.Mutex
	tokens float64
	last   time.Time
}

func (l *loginLimiter) allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.tokens = min(loginBurst, l.tokens+now.Sub(l.last).Seconds()/loginRefill.Seconds())
	l.last = now
	return l.tokens >= 1
}

func (l *loginLimiter) fail() {
	l.mu.Lock()
	l.tokens--
	l.mu.Unlock()
}
