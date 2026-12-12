package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterBurstAndRefill(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	l := New(2, func() time.Time { return now })
	if !l.Allow("1.1.1.1") || !l.Allow("1.1.1.1") {
		t.Fatal("first two should pass")
	}
	if l.Allow("1.1.1.1") {
		t.Fatal("third should be limited")
	}
	if !l.Allow("2.2.2.2") {
		t.Fatal("other IP should pass")
	}
	now = now.Add(31 * time.Second)
	if !l.Allow("1.1.1.1") {
		t.Fatal("should refill after 30s at 2/min")
	}
}
