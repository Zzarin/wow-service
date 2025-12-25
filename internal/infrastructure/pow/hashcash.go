package pow

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"time"
)

type Hashcash struct {
	defaultDifficulty uint8
}

func NewHashcash(defaultDifficulty uint8) *Hashcash {
	return &Hashcash{
		defaultDifficulty: defaultDifficulty,
	}
}

func NewHashcashWithoutDifficulty() *Hashcash {
	return &Hashcash{
		defaultDifficulty: 0,
	}
}

func (h *Hashcash) GenerateChallenge(difficulty uint8) ([]byte, int64, error) {
	if difficulty == 0 {
		difficulty = h.defaultDifficulty
	}

	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		return nil, 0, fmt.Errorf("failed to generate challenge: %w", err)
	}

	timestamp := time.Now().Unix()

	return challenge, timestamp, nil
}

func (h *Hashcash) Verify(challenge []byte, nonce uint64, timestamp int64, difficulty uint8, providedHash []byte) (bool, error) {
	// Check timestamp (not older than 5 minutes)
	if time.Now().Unix()-timestamp > 300 {
		return false, fmt.Errorf("challenge expired")
	}

	hash := h.calculateHash(challenge, nonce, timestamp)

	if len(providedHash) != 32 {
		return false, fmt.Errorf("invalid hash length")
	}

	for i := 0; i < 32; i++ {
		if hash[i] != providedHash[i] {
			return false, fmt.Errorf("hash mismatch")
		}
	}

	// Check difficulty: count leading zero bits
	zeroBytes := difficulty / 8
	zeroBits := difficulty % 8

	for i := 0; i < int(zeroBytes); i++ {
		if hash[i] != 0 {
			return false, fmt.Errorf("difficulty not met")
		}
	}

	// Check partial byte if needed (for non-byte-aligned difficulties)
	if zeroBits > 0 {
		mask := uint8(0xFF) << (8 - zeroBits)
		if hash[zeroBytes]&mask != 0 {
			return false, fmt.Errorf("difficulty not met")
		}
	}

	return true, nil
}

func (h *Hashcash) CalculateHash(challenge []byte, nonce uint64, timestamp int64) []byte {
	return h.calculateHash(challenge, nonce, timestamp)
}

func (h *Hashcash) calculateHash(challenge []byte, nonce uint64, timestamp int64) []byte {
	hasher := sha256.New()
	hasher.Write(challenge)

	// Use little endian for nonce and timestamp to match client implementation
	nonceBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(nonceBytes, nonce)
	hasher.Write(nonceBytes)

	timestampBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(timestampBytes, uint64(timestamp))
	hasher.Write(timestampBytes)

	return hasher.Sum(nil)
}

func (h *Hashcash) CheckDifficulty(hash []byte, difficulty uint8) bool {
	zeroBytes := difficulty / 8
	zeroBits := difficulty % 8

	for i := 0; i < int(zeroBytes); i++ {
		if hash[i] != 0 {
			return false
		}
	}

	// Check partial byte for non-byte-aligned difficulties
	if zeroBits > 0 {
		mask := uint8(0xFF) << (8 - zeroBits)
		if hash[zeroBytes]&mask != 0 {
			return false
		}
	}

	return true
}

func (h *Hashcash) Solve(challenge []byte, difficulty uint8, timestamp int64) (uint64, []byte) {
	var nonce uint64
	maxNonce := uint64(1) << 63 // Limit to prevent infinite loop

	for nonce = 0; nonce < maxNonce; nonce++ {
		hash := h.CalculateHash(challenge, nonce, timestamp)
		if h.CheckDifficulty(hash, difficulty) {
			return nonce, hash
		}
	}

	return 0, nil
}

