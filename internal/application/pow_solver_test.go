package application

import (
	"testing"
	"time"

	"wow-service/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPOWSolver_SolveChallenge(t *testing.T) {
	solver := NewPOWSolver()

	challenge := &domain.Challenge{
		Data:       make([]byte, 32),
		Difficulty: 2, // Low difficulty for faster test
		Timestamp:  time.Now().Unix(),
	}

	for i := range challenge.Data {
		challenge.Data[i] = byte(i)
	}

	solution, err := solver.SolveChallenge(challenge)
	require.NoError(t, err)
	assert.NotNil(t, solution)
	assert.Equal(t, challenge.Data, solution.Challenge)
	assert.NotEqual(t, uint64(0), solution.Nonce)
	assert.Equal(t, 32, len(solution.Hash))
}


