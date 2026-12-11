// Package ratelimit is a small in-process token-bucket limiter for write
// endpoints. One instance bounds one write class; state is per-process,
// which the spec accepts for this slice's single API instance.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter allows up to limitPerMinute actions per key per minute, refilling
// continuously. A zero-value clock uses the real one.
type Limiter struct {
	mu             sync.Mutex
	limitPerMinute float64
	now            func() time.Time
	buckets        map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

// New builds a limiter allowing limitPerMinute actions per key per minute.
func New(limitPerMinute int, now func() time.Time) *Limiter {
	if now == nil {
		now = func() time.Time { return time.Now() }
	}
	return &Limiter{
		limitPerMinute: float64(limitPerMinute),
		now:            now,
		buckets:        make(map[string]*bucket),
	}
}

// Allow consumes one token for key, reporting whether the action may proceed.
func (l *Limiter) Allow(key string) bool {
	if l == nil || l.limitPerMinute <= 0 {
		return true
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.limitPerMinute, last: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Minutes()
	b.tokens += elapsed * l.limitPerMinute
	if b.tokens > l.limitPerMinute {
		b.tokens = l.limitPerMinute
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
