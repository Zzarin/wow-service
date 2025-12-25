package domain

import "time"

// Challenge represents a POW challenge
type Challenge struct {
	Data       []byte
	Difficulty uint8
	Timestamp  int64
	ExpiresAt  time.Time
}

// IsExpired checks if the challenge has expired
func (c *Challenge) IsExpired() bool {
	return time.Now().After(c.ExpiresAt)
}


