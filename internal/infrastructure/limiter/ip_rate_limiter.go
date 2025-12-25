package limiter

import (
	"sync"
	"time"
)

type IPRateLimiter struct {
	mu          sync.RWMutex
	requests    map[string][]time.Time
	maxRequests int
	window      time.Duration
	cleanupTick *time.Ticker
	done        chan struct{}
}

func NewIPRateLimiter(maxRequests int, window time.Duration) *IPRateLimiter {
	limiter := &IPRateLimiter{
		requests:    make(map[string][]time.Time),
		maxRequests: maxRequests,
		window:      window,
		done:        make(chan struct{}),
	}

	limiter.cleanupTick = time.NewTicker(window)
	go limiter.cleanup()

	return limiter
}

func (l *IPRateLimiter) Allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)

	requests, exists := l.requests[ip]
	if !exists {
		requests = make([]time.Time, 0, l.maxRequests)
	}

	validRequests := make([]time.Time, 0, len(requests))
	for _, reqTime := range requests {
		if reqTime.After(cutoff) {
			validRequests = append(validRequests, reqTime)
		}
	}

	if len(validRequests) >= l.maxRequests {
		return false
	}

	validRequests = append(validRequests, now)
	l.requests[ip] = validRequests

	return true
}

func (l *IPRateLimiter) cleanup() {
	for {
		select {
		case <-l.cleanupTick.C:
			l.mu.Lock()
			// Keep entries for 2x window to prevent race conditions
			cutoff := time.Now().Add(-l.window * 2)

			for ip, requests := range l.requests {
				validRequests := make([]time.Time, 0)
				for _, reqTime := range requests {
					if reqTime.After(cutoff) {
						validRequests = append(validRequests, reqTime)
					}
				}

				if len(validRequests) == 0 {
					delete(l.requests, ip)
				} else {
					l.requests[ip] = validRequests
				}
			}
			l.mu.Unlock()

		case <-l.done:
			return
		}
	}
}

// Stop stops the cleanup goroutine
func (l *IPRateLimiter) Stop() {
	close(l.done)
	l.cleanupTick.Stop()
}

