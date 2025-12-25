package storage

import (
	"bufio"
	"math/rand"
	"os"
	"sync"
	"time"
)

type QuoteStorage struct {
	mu     sync.RWMutex
	quotes []string
	rng    *rand.Rand
}

func NewQuoteStorage() *QuoteStorage {
	return &QuoteStorage{
		quotes: make([]string, 0),
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *QuoteStorage) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	s.mu.Lock()
	defer s.mu.Unlock()

	scanner := bufio.NewScanner(file)
	s.quotes = make([]string, 0)

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 0 {
			s.quotes = append(s.quotes, line)
		}
	}

	return scanner.Err()
}

func (s *QuoteStorage) GetRandomQuote() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.quotes) == 0 {
		return "No quotes available"
	}

	index := s.rng.Intn(len(s.quotes))
	return s.quotes[index]
}

func (s *QuoteStorage) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.quotes)
}

