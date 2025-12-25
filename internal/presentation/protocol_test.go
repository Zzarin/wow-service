package presentation

import (
	"bytes"
	"testing"

	"wow-service/pkg/protocol"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProtocol_WriteReadChallenge(t *testing.T) {
	p := NewProtocol()

	var challenge [32]byte
	for i := range challenge {
		challenge[i] = byte(i)
	}
	difficulty := uint8(4)
	timestamp := int64(1234567890)

	// Write challenge
	var buf bytes.Buffer
	err := p.WriteChallenge(&buf, challenge, difficulty, timestamp)
	require.NoError(t, err)

	// Read challenge
	readChallenge, err := p.ReadChallenge(&buf)
	require.NoError(t, err)
	assert.Equal(t, uint8(protocol.MsgTypeChallenge), readChallenge.Type)
	assert.Equal(t, challenge, readChallenge.Challenge)
	assert.Equal(t, difficulty, readChallenge.Difficulty)
	assert.Equal(t, timestamp, readChallenge.Timestamp)
}

func TestProtocol_WriteReadSolution(t *testing.T) {
	p := NewProtocol()

	var challenge [32]byte
	var hash [32]byte
	for i := range challenge {
		challenge[i] = byte(i)
		hash[i] = byte(i + 32)
	}
	nonce := uint64(12345)

	// Write solution
	var buf bytes.Buffer
	err := p.WriteSolution(&buf, challenge, nonce, hash)
	require.NoError(t, err)

	// Read solution
	readSolution, err := p.ReadSolution(&buf)
	require.NoError(t, err)
	assert.Equal(t, uint8(protocol.MsgTypeSolution), readSolution.Type)
	assert.Equal(t, challenge, readSolution.Challenge)
	assert.Equal(t, nonce, readSolution.Nonce)
	assert.Equal(t, hash, readSolution.Hash)
}

func TestProtocol_WriteReadQuote(t *testing.T) {
	p := NewProtocol()

	quote := "The only way to do great work is to love what you do."

	// Write quote
	var buf bytes.Buffer
	err := p.WriteQuote(&buf, quote)
	require.NoError(t, err)

	// Read quote
	readQuote, err := p.ReadQuote(&buf)
	require.NoError(t, err)
	assert.Equal(t, uint8(protocol.MsgTypeQuote), readQuote.Type)
	assert.Equal(t, uint32(len(quote)), readQuote.Length)
	assert.Equal(t, quote, string(readQuote.Quote))
}

func TestProtocol_ReadChallenge_InvalidType(t *testing.T) {
	p := NewProtocol()

	// Write invalid message type
	var buf bytes.Buffer
	buf.WriteByte(0xFF) // Invalid type

	_, err := p.ReadChallenge(&buf)
	assert.Error(t, err)
}

func TestProtocol_ReadQuote_InvalidLength(t *testing.T) {
	p := NewProtocol()

	// Write quote with invalid length (too large)
	var buf bytes.Buffer
	buf.WriteByte(protocol.MsgTypeQuote)
	// Write length that's too large (11MB)
	length := uint32(11 * 1024 * 1024)
	buf.Write([]byte{
		byte(length >> 24),
		byte(length >> 16),
		byte(length >> 8),
		byte(length),
	})

	_, err := p.ReadQuote(&buf)
	assert.Error(t, err)
}


