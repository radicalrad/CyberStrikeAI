package webhookauth

import (
	"sync"
	"time"
)

type rateEntry struct {
	count    int
	windowAt time.Time
}

// RateLimiter applies a per-key one-minute window. The zero value is ready to
// use and safe for concurrent callers.
type RateLimiter struct {
	mu      sync.Mutex
	entries map[string]rateEntry
}

// Allow records one request for key using the wall clock and reports whether
// it is inside limit. A non-positive limit disables the check.
func (r *RateLimiter) Allow(key string, limit int) bool {
	return r.AllowAt(key, limit, time.Now())
}

// AllowAt is Allow with an explicit clock, so callers with an injectable clock
// (and tests) share the same window semantics.
func (r *RateLimiter) AllowAt(key string, limit int, now time.Time) bool {
	if limit <= 0 {
		return true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.entries == nil {
		r.entries = map[string]rateEntry{}
	}
	entry, ok := r.entries[key]
	if !ok || now.Sub(entry.windowAt) > time.Minute {
		r.entries[key] = rateEntry{count: 1, windowAt: now}
		return true
	}
	if entry.count >= limit {
		return false
	}
	entry.count++
	r.entries[key] = entry
	return true
}
