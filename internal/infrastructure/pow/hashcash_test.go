package pow

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashcash_GenerateChallenge(t *testing.T) {
	h := NewHashcash(4)

	challenge, timestamp, err := h.GenerateChallenge(4)
	require.NoError(t, err)
	assert.NotNil(t, challenge)
	assert.Equal(t, 32, len(challenge))
	assert.Greater(t, timestamp, int64(0))
}

func TestHashcash_CalculateHash(t *testing.T) {
	h := NewHashcash(4)

	challenge := make([]byte, 32)
	for i := range challenge {
		challenge[i] = byte(i)
	}

	nonce := uint64(12345)
	timestamp := time.Now().Unix()

	hash := h.CalculateHash(challenge, nonce, timestamp)
	assert.Equal(t, 32, len(hash))
}

func TestHashcash_CheckDifficulty(t *testing.T) {
	h := NewHashcash(4)

	// Test with hash that has 4 leading zeros (first 4 bits of first byte are zeros)
	hash1 := []byte{0x0F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF} // 0x0F = 0000 1111, first 4 bits are 0
	assert.True(t, h.CheckDifficulty(hash1, 4))

	// Test with hash that has 3 leading zeros (first 3 bits of first byte are zeros, but 4th is 1)
	hash2 := []byte{0x1F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF} // 0x1F = 0001 1111, first 3 bits are 0, 4th is 1
	assert.False(t, h.CheckDifficulty(hash2, 4))

	// Test with hash that has 5 leading zeros (first byte is 0, first bit of second byte is 0)
	hash3 := []byte{0x00, 0x7F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF} // First byte 0, second byte 0x7F = 0111 1111, first bit is 0
	assert.True(t, h.CheckDifficulty(hash3, 4))
	assert.True(t, h.CheckDifficulty(hash3, 5))
}

func TestHashcash_Verify(t *testing.T) {
	h := NewHashcash(4)

	challenge := make([]byte, 32)
	for i := range challenge {
		challenge[i] = byte(i)
	}

	timestamp := time.Now().Unix()

	// Find a valid nonce (brute force for difficulty 2)
	difficulty := uint8(2)
	var validNonce uint64
	var validHash []byte
	found := false

	for nonce := uint64(0); nonce < 1000000; nonce++ {
		hash := h.CalculateHash(challenge, nonce, timestamp)
		if h.CheckDifficulty(hash, difficulty) {
			validNonce = nonce
			validHash = hash
			found = true
			break
		}
	}

	require.True(t, found, "Should find a valid nonce")

	// Verify the solution
	valid, err := h.Verify(challenge, validNonce, timestamp, difficulty, validHash)
	assert.NoError(t, err)
	assert.True(t, valid)

	// Test with invalid hash
	invalidHash := make([]byte, 32)
	copy(invalidHash, validHash)
	invalidHash[0] = 0xFF

	valid, err = h.Verify(challenge, validNonce, timestamp, difficulty, invalidHash)
	assert.Error(t, err)
	assert.False(t, valid)

	// Test with expired timestamp
	oldTimestamp := time.Now().Unix() - 400 // 400 seconds ago
	valid, err = h.Verify(challenge, validNonce, oldTimestamp, difficulty, validHash)
	assert.Error(t, err)
	assert.False(t, valid)
}

func TestHashcash_Verify_InvalidHashLength(t *testing.T) {
	h := NewHashcash(4)

	challenge := make([]byte, 32)
	nonce := uint64(123)
	timestamp := time.Now().Unix()
	invalidHash := make([]byte, 16) // Wrong length

	valid, err := h.Verify(challenge, nonce, timestamp, 4, invalidHash)
	assert.Error(t, err)
	assert.False(t, valid)
}


