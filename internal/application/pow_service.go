package application

import (
	"fmt"

	"wow-service/internal/infrastructure/pow"
	"wow-service/internal/infrastructure/storage"
)

type POWService struct {
	pow           *pow.Hashcash
	challengeStore *storage.ChallengeStore
}

func NewPOWService(powService *pow.Hashcash, challengeStore *storage.ChallengeStore) *POWService {
	return &POWService{
		pow:           powService,
		challengeStore: challengeStore,
	}
}

func (s *POWService) VerifySolution(challengeKey string, challenge []byte, nonce uint64, timestamp int64, difficulty uint8, hash []byte) (bool, error) {
	_, exists := s.challengeStore.Get(challengeKey)
	if !exists {
		return false, fmt.Errorf("challenge not found or expired")
	}

	valid, err := s.pow.Verify(challenge, nonce, timestamp, difficulty, hash)
	if err != nil {
		return false, err
	}

	if !valid {
		return false, fmt.Errorf("invalid POW solution")
	}

	// Delete challenge after successful verification (one-time use prevents replay attacks)
	s.challengeStore.Delete(challengeKey)

	return true, nil
}

