package limiter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIPRateLimiter_Allow(t *testing.T) {
	limiter := NewIPRateLimiter(5, 1*time.Minute)
	defer limiter.Stop()

	ip := "192.168.1.1"

	// First 5 requests should be allowed
	for i := 0; i < 5; i++ {
		assert.True(t, limiter.Allow(ip), "Request %d should be allowed", i+1)
	}

	// 6th request should be denied
	assert.False(t, limiter.Allow(ip), "6th request should be denied")
}

func TestIPRateLimiter_DifferentIPs(t *testing.T) {
	limiter := NewIPRateLimiter(3, 1*time.Minute)
	defer limiter.Stop()

	ip1 := "192.168.1.1"
	ip2 := "192.168.1.2"

	// Both IPs should be able to make requests
	assert.True(t, limiter.Allow(ip1))
	assert.True(t, limiter.Allow(ip2))
	assert.True(t, limiter.Allow(ip1))
	assert.True(t, limiter.Allow(ip2))
	assert.True(t, limiter.Allow(ip1))
	assert.True(t, limiter.Allow(ip2))

	// Both should be at limit
	assert.False(t, limiter.Allow(ip1))
	assert.False(t, limiter.Allow(ip2))
}

func TestIPRateLimiter_WindowExpiration(t *testing.T) {
	limiter := NewIPRateLimiter(2, 100*time.Millisecond)
	defer limiter.Stop()

	ip := "192.168.1.1"

	// Make 2 requests
	assert.True(t, limiter.Allow(ip))
	assert.True(t, limiter.Allow(ip))

	// 3rd should be denied
	assert.False(t, limiter.Allow(ip))

	// Wait for window to expire
	time.Sleep(150 * time.Millisecond)

	// Should be able to make requests again
	assert.True(t, limiter.Allow(ip))
}


