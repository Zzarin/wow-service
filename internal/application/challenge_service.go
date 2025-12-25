package application

import (
	"fmt"

	"wow-service/internal/infrastructure/pow"
)

type ChallengeService struct {
	pow        *pow.Hashcash
	difficulty uint8
}

func NewChallengeService(powService *pow.Hashcash, difficulty uint8) *ChallengeService {
	return &ChallengeService{
		pow:        powService,
		difficulty: difficulty,
	}
}

func (s *ChallengeService) GenerateChallenge() ([]byte, int64, error) {
	return s.pow.GenerateChallenge(s.difficulty)
}

func (s *ChallengeService) GenerateChallengeKey(challenge []byte, timestamp int64) string {
	// Use first 16 bytes as key for efficient lookup
	key := fmt.Sprintf("%x", challenge[:16])
	return key
}

