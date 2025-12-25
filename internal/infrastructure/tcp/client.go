package tcp

import (
	"encoding/binary"
	"fmt"
	"io"
	"log/slog"
	"net"
	"time"

	"wow-service/internal/application"
	"wow-service/internal/domain"
	"wow-service/internal/presentation"
	"wow-service/pkg/protocol"
)

type Client struct {
	host      string
	port      string
	timeout   time.Duration
	protocol  *presentation.Protocol
	powSolver *application.POWSolver
}

func NewClient(host, port string, timeout time.Duration) *Client {
	return &Client{
		host:      host,
		port:      port,
		timeout:   timeout,
		protocol:  presentation.NewProtocol(),
		powSolver: application.NewPOWSolver(),
	}
}

func (c *Client) Connect() (string, error) {
	address := fmt.Sprintf("%s:%s", c.host, c.port)

	conn, err := net.DialTimeout("tcp", address, c.timeout)
	if err != nil {
		return "", fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(c.timeout * 2))

	challengeMsg, err := c.readChallengeOrError(conn)
	if err != nil {
		return "", err
	}

	slog.Info("Received challenge", "difficulty", challengeMsg.Difficulty, "timestamp", challengeMsg.Timestamp)

	challenge := &domain.Challenge{
		Data:       challengeMsg.Challenge[:],
		Difficulty: challengeMsg.Difficulty,
		Timestamp:  challengeMsg.Timestamp,
	}

	slog.Info("Solving POW challenge", "difficulty", challenge.Difficulty)
	startTime := time.Now()
	solution, err := c.powSolver.SolveChallenge(challenge)
	if err != nil {
		return "", fmt.Errorf("failed to solve challenge: %w", err)
	}
	duration := time.Since(startTime)
	slog.Info("POW solved", "duration", duration, "nonce", solution.Nonce)

	var challengeArray [32]byte
	copy(challengeArray[:], solution.Challenge)
	var hashArray [32]byte
	copy(hashArray[:], solution.Hash)

	if err := c.protocol.WriteSolution(conn, challengeArray, solution.Nonce, hashArray); err != nil {
		return "", fmt.Errorf("failed to send solution: %w", err)
	}

	slog.Info("Solution sent, waiting for quote...")

	quoteMsg, err := c.readQuoteOrError(conn)
	if err != nil {
		return "", err
	}

	quote := string(quoteMsg.Quote)
	slog.Info("Received quote", "quote", quote)

	return quote, nil
}

func (c *Client) readChallengeOrError(conn net.Conn) (*protocol.ChallengeMessage, error) {
	var msgType uint8
	if err := binary.Read(conn, binary.BigEndian, &msgType); err != nil {
		return nil, fmt.Errorf("failed to read message type: %w", err)
	}

	if msgType == protocol.MsgTypeError {
		var code uint8
		if err := binary.Read(conn, binary.BigEndian, &code); err != nil {
			return nil, fmt.Errorf("failed to read error code: %w", err)
		}
		var length uint32
		if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
			return nil, fmt.Errorf("failed to read error length: %w", err)
		}
		message := make([]byte, length)
		if _, err := io.ReadFull(conn, message); err != nil {
			return nil, fmt.Errorf("failed to read error message: %w", err)
		}
		return nil, fmt.Errorf("server error: %s", string(message))
	}

	challengeMsg := &protocol.ChallengeMessage{
		Type: msgType,
	}
	
	if _, err := io.ReadFull(conn, challengeMsg.Challenge[:]); err != nil {
		return nil, fmt.Errorf("failed to read challenge: %w", err)
	}
	
	if err := binary.Read(conn, binary.BigEndian, &challengeMsg.Difficulty); err != nil {
		return nil, fmt.Errorf("failed to read difficulty: %w", err)
	}
	
	if err := binary.Read(conn, binary.BigEndian, &challengeMsg.Timestamp); err != nil {
		return nil, fmt.Errorf("failed to read timestamp: %w", err)
	}
	
	if err := binary.Read(conn, binary.BigEndian, &challengeMsg.Nonce); err != nil {
		return nil, fmt.Errorf("failed to read nonce: %w", err)
	}
	
	return challengeMsg, nil
}

func (c *Client) readQuoteOrError(conn net.Conn) (*protocol.QuoteMessage, error) {
	var msgType uint8
	if err := binary.Read(conn, binary.BigEndian, &msgType); err != nil {
		return nil, fmt.Errorf("failed to read message type: %w", err)
	}

	if msgType == protocol.MsgTypeError {
		var code uint8
		if err := binary.Read(conn, binary.BigEndian, &code); err != nil {
			return nil, fmt.Errorf("failed to read error code: %w", err)
		}
		var length uint32
		if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
			return nil, fmt.Errorf("failed to read error length: %w", err)
		}
		message := make([]byte, length)
		if _, err := io.ReadFull(conn, message); err != nil {
			return nil, fmt.Errorf("failed to read error message: %w", err)
		}
		return nil, fmt.Errorf("server error: %s", string(message))
	}

	quoteMsg := &protocol.QuoteMessage{
		Type: msgType,
	}
	
	if err := binary.Read(conn, binary.BigEndian, &quoteMsg.Length); err != nil {
		return nil, fmt.Errorf("failed to read quote length: %w", err)
	}
	
	// Prevent DoS by limiting quote size
	if quoteMsg.Length > 10*1024*1024 {
		return nil, fmt.Errorf("quote length too large: %d", quoteMsg.Length)
	}
	
	quoteMsg.Quote = make([]byte, quoteMsg.Length)
	if _, err := io.ReadFull(conn, quoteMsg.Quote); err != nil {
		return nil, fmt.Errorf("failed to read quote: %w", err)
	}
	
	return quoteMsg, nil
}

