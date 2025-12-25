package tcp

import (
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
	"wow-service/internal/application"
	"wow-service/internal/domain"
	"wow-service/internal/infrastructure/limiter"
	"wow-service/internal/infrastructure/pow"
	"wow-service/internal/infrastructure/storage"
	"wow-service/internal/presentation"
	"wow-service/pkg/protocol"
)

// Config holds server configuration
type Config struct {
	Port              string
	Difficulty        uint8
	ChallengeTimeout  time.Duration
	MaxConnections    int
	RateLimitRequests int
	RateLimitWindow   time.Duration
	ChallengeTTL      time.Duration
	QuotesFile        string
}

// DefaultConfig returns default server configuration
func DefaultConfig() Config {
	return Config{
		Port:              ":8080",
		Difficulty:        4,
		ChallengeTimeout:  2 * time.Minute,
		MaxConnections:    1000,
		RateLimitRequests: 5,
		RateLimitWindow:   1 * time.Minute,
		ChallengeTTL:      5 * time.Minute,
		QuotesFile:        "quotes/wisdom.txt",
	}
}

type ConnectionState int

const (
	StateWaitingChallenge ConnectionState = iota
	StateWaitingSolution
	StateVerified
)

type ConnectionInfo struct {
	Conn        net.Conn
	ClientID    string
	State       ConnectionState
	ChallengeKey string
	Challenge   []byte
	Timestamp   int64
	Solution    *protocol.SolutionMessage
	Mu          sync.Mutex
}

type Server struct {
	config           Config
	listener         net.Listener
	activeConnections sync.Map
	connectionCount  int32
	connectionMu     sync.Mutex
	shutdown         bool
	shutdownMu       sync.RWMutex
	shutdownWg       sync.WaitGroup
	rateLimiter      *limiter.IPRateLimiter
	challengeStore   *storage.ChallengeStore
	quoteStorage     *storage.QuoteStorage
	challengeService *application.ChallengeService
	powService       *application.POWService
	quoteService     *application.QuoteService
	protocol         *presentation.Protocol
	pow              *pow.Hashcash
}

func NewServer(config Config) (*Server, error) {
	quoteStorage := storage.NewQuoteStorage()
	if err := quoteStorage.LoadFromFile(config.QuotesFile); err != nil {
		return nil, fmt.Errorf("failed to load quotes: %w", err)
	}

	rateLimiter := limiter.NewIPRateLimiter(config.RateLimitRequests, config.RateLimitWindow)
	challengeStore := storage.NewChallengeStore(config.ChallengeTTL)
	powService := pow.NewHashcash(config.Difficulty)

	challengeService := application.NewChallengeService(powService, config.Difficulty)
	powServiceApp := application.NewPOWService(powService, challengeStore)
	quoteService := application.NewQuoteService(quoteStorage)
	protocol := presentation.NewProtocol()

	return &Server{
		config:           config,
		rateLimiter:      rateLimiter,
		challengeStore:   challengeStore,
		quoteStorage:     quoteStorage,
		challengeService: challengeService,
		powService:       powServiceApp,
		quoteService:     quoteService,
		protocol:         protocol,
		pow:              powService,
	}, nil
}

func (s *Server) isShuttingDown() bool {
	s.shutdownMu.RLock()
	defer s.shutdownMu.RUnlock()
	return s.shutdown
}

func (s *Server) setShuttingDown() {
	s.shutdownMu.Lock()
	defer s.shutdownMu.Unlock()
	s.shutdown = true
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.config.Port)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.config.Port, err)
	}

	s.listener = listener
	slog.Info("Server started", "port", s.config.Port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			// If we're shutting down, this is expected
			if s.isShuttingDown() {
				break
			}
			slog.Warn("Failed to accept connection", "error", err)
			continue
		}

		if s.isShuttingDown() {
			conn.Close()
			continue
		}

		if !s.canAcceptConnection() {
			conn.Close()
			continue
		}

		s.shutdownWg.Add(1)
		go s.handleConnection(conn)
	}

	return nil
}

func (s *Server) canAcceptConnection() bool {
	s.connectionMu.Lock()
	defer s.connectionMu.Unlock()

	if s.connectionCount >= int32(s.config.MaxConnections) {
		return false
	}

	s.connectionCount++
	return true
}

func (s *Server) releaseConnection() {
	s.connectionMu.Lock()
	defer s.connectionMu.Unlock()

	if s.connectionCount > 0 {
		s.connectionCount--
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer s.shutdownWg.Done()
	defer conn.Close()
	defer s.releaseConnection()

	clientIP := conn.RemoteAddr().(*net.TCPAddr).IP.String()
	clientID := uuid.New().String()
	connID := fmt.Sprintf("%s-%d", clientIP, time.Now().UnixNano())

	connInfo := &ConnectionInfo{
		Conn:     conn,
		ClientID: clientID,
		State:    StateWaitingChallenge,
	}

	s.activeConnections.Store(connID, connInfo)
	defer s.activeConnections.Delete(connID)

	slog.Info("Client request received", "client_id", clientID, "ip", clientIP)

	if !s.rateLimiter.Allow(clientIP) {
		slog.Warn("Rate limit exceeded", "client_id", clientID, "ip", clientIP)
		return
	}

	if s.isShuttingDown() {
		s.protocol.WriteError(conn, 1, "Server is shutting down")
		return
	}

	conn.SetDeadline(time.Now().Add(s.config.ChallengeTimeout))

	challengeBytes, timestamp, err := s.challengeService.GenerateChallenge()
	if err != nil {
		slog.Error("Failed to generate challenge", "error", err, "client_id", clientID, "ip", clientIP)
		return
	}

	challengeKey := s.challengeService.GenerateChallengeKey(challengeBytes, timestamp)

	var challengeArray [32]byte
	copy(challengeArray[:], challengeBytes)
	challenge := &domain.Challenge{
		Data:       challengeBytes,
		Difficulty: s.config.Difficulty,
		Timestamp:  timestamp,
	}
	s.challengeStore.Store(challengeKey, challenge)

	connInfo.Mu.Lock()
	connInfo.ChallengeKey = challengeKey
	connInfo.Challenge = challengeBytes
	connInfo.Timestamp = timestamp
	connInfo.State = StateWaitingSolution
	connInfo.Mu.Unlock()

	if err := s.protocol.WriteChallenge(conn, challengeArray, s.config.Difficulty, timestamp); err != nil {
		slog.Error("Failed to send challenge", "error", err, "client_id", clientID, "ip", clientIP)
		return
	}

	slog.Info("Challenge sent to client", "client_id", clientID, "ip", clientIP)

	if s.isShuttingDown() {
		s.protocol.WriteError(conn, 1, "Server is shutting down")
		return
	}

	conn.SetDeadline(time.Now().Add(s.config.ChallengeTimeout))
	solution, err := s.protocol.ReadSolution(conn)
	if err != nil {
		slog.Warn("Failed to read solution", "error", err, "client_id", clientID, "ip", clientIP)
		return
	}

	connInfo.Mu.Lock()
	connInfo.Solution = solution
	connInfo.Mu.Unlock()

	challengeBytesFromSolution := solution.Challenge[:]
	valid, err := s.powService.VerifySolution(
		challengeKey,
		challengeBytesFromSolution,
		solution.Nonce,
		timestamp,
		s.config.Difficulty,
		solution.Hash[:],
	)

	if err != nil || !valid {
		slog.Warn("Invalid solution", "client_id", clientID, "ip", clientIP, "error", err)
		return
	}

	connInfo.Mu.Lock()
	connInfo.State = StateVerified
	connInfo.Mu.Unlock()

	// Send quote even if shutting down (verified connections deserve their quote)
	quote := s.quoteService.GetRandomQuote()
	if err := s.protocol.WriteQuote(conn, quote); err != nil {
		slog.Error("Failed to send quote", "error", err, "client_id", clientID, "ip", clientIP)
		return
	}

	slog.Info("Solution received and quote sent", "client_id", clientID, "nonce", solution.Nonce, "quote", quote)
}

func (s *Server) Stop() error {
	slog.Info("Initiating graceful shutdown...")

	s.setShuttingDown()

	if s.listener != nil {
		if err := s.listener.Close(); err != nil {
			slog.Error("Error closing listener", "error", err)
		}
	}

	// Wait for connections that are verifying solutions
	slog.Info("Waiting for active connections to complete...")
	time.Sleep(2 * time.Second)

	s.activeConnections.Range(func(key, value interface{}) bool {
		connInfo, ok := value.(*ConnectionInfo)
		if !ok {
			return true
		}

		connInfo.Mu.Lock()
		state := connInfo.State
		conn := connInfo.Conn
		connInfo.Mu.Unlock()

		if state == StateVerified {
			quote := s.quoteService.GetRandomQuote()
			s.protocol.WriteQuote(conn, quote)
		} else {
			s.protocol.WriteError(conn, 1, "Server is shutting down")
		}

		conn.Close()
		return true
	})

	slog.Info("Waiting for connection handlers to finish...")
	done := make(chan struct{})
	go func() {
		s.shutdownWg.Wait()
		close(done)
	}()

	select {
	case <-done:
		slog.Info("All connections closed")
	case <-time.After(10 * time.Second):
		slog.Warn("Timeout waiting for connections, forcing shutdown")
	}

	s.rateLimiter.Stop()
	s.challengeStore.Stop()

	slog.Info("Server stopped")
	return nil
}

