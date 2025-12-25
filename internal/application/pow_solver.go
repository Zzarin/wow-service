package application

import (
	"wow-service/internal/domain"
	"wow-service/internal/infrastructure/pow"
)

type POWSolver struct {
	hashcash *pow.Hashcash
}

func NewPOWSolver() *POWSolver {
	return &POWSolver{
		hashcash: pow.NewHashcashWithoutDifficulty(),
	}
}

func (s *POWSolver) SolveChallenge(challenge *domain.Challenge) (*domain.Solution, error) {
	nonce, hash := s.hashcash.Solve(challenge.Data, challenge.Difficulty, challenge.Timestamp)

	if hash == nil {
		return nil, ErrNoSolutionFound
	}

	return &domain.Solution{
		Challenge: challenge.Data,
		Nonce:     nonce,
		Hash:      hash,
	}, nil
}

var ErrNoSolutionFound = &POWError{Message: "no solution found"}

type POWError struct {
	Message string
}

func (e *POWError) Error() string {
	return e.Message
}

