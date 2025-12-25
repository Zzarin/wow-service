package storage

import (
	"sync"
	"time"

	"wow-service/internal/domain"
)

type ChallengeStore struct {
	mu         sync.RWMutex
	challenges map[string]*domain.Challenge
	ttl        time.Duration
	cleanupTick *time.Ticker
	done       chan struct{}
}

func NewChallengeStore(ttl time.Duration) *ChallengeStore {
	store := &ChallengeStore{
		challenges: make(map[string]*domain.Challenge),
		ttl:        ttl,
		done:       make(chan struct{}),
	}

	// Cleanup every half TTL to prevent memory leaks
	store.cleanupTick = time.NewTicker(ttl / 2)
	go store.cleanup()

	return store
}

func (s *ChallengeStore) Store(key string, challenge *domain.Challenge) {
	s.mu.Lock()
	defer s.mu.Unlock()

	challenge.ExpiresAt = time.Now().Add(s.ttl)
	s.challenges[key] = challenge
}

func (s *ChallengeStore) Get(key string) (*domain.Challenge, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	challenge, exists := s.challenges[key]
	if !exists {
		return nil, false
	}

	if challenge.IsExpired() {
		return nil, false
	}

	return challenge, true
}

func (s *ChallengeStore) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.challenges, key)
}

func (s *ChallengeStore) cleanup() {
	for {
		select {
		case <-s.cleanupTick.C:
			s.mu.Lock()
			now := time.Now()

			for key, challenge := range s.challenges {
				if challenge.IsExpired() || now.After(challenge.ExpiresAt) {
					delete(s.challenges, key)
				}
			}
			s.mu.Unlock()

		case <-s.done:
			return
		}
	}
}

func (s *ChallengeStore) Stop() {
	close(s.done)
	s.cleanupTick.Stop()
}

// Range calls f for each challenge in the store
func (s *ChallengeStore) Range(f func(key string, challenge *domain.Challenge) bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for key, challenge := range s.challenges {
		if !f(key, challenge) {
			break
		}
	}
}

