package application

import "wow-service/internal/infrastructure/storage"

type QuoteService struct {
	storage *storage.QuoteStorage
}

func NewQuoteService(storage *storage.QuoteStorage) *QuoteService {
	return &QuoteService{
		storage: storage,
	}
}

func (s *QuoteService) GetRandomQuote() string {
	return s.storage.GetRandomQuote()
}

