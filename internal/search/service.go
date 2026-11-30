// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/search/service.go

package search

import (
	"context"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
)

// Repository is the small read boundary used by the search service.
type Repository interface {
	Search(context.Context, Query, string) (catalog.Page, error)
}

// Service bounds simultaneous database searches and their total time budget.
type Service struct {
	repository Repository
	timeout    time.Duration
	slots      chan struct{}
}

// New creates a service with four concurrent searches, matching the reader pool.
func New(repository Repository, timeout time.Duration) *Service {
	return &Service{repository: repository, timeout: timeout, slots: make(chan struct{}, 4)}
}

// Find compiles literals before allocating database work.
func (s *Service) Find(ctx context.Context, input, mode, cursor string) (catalog.Page, error) {
	q, err := Compile(input, mode)
	if err != nil {
		return catalog.Page{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return catalog.Page{}, ctx.Err()
	}
	return s.repository.Search(ctx, q, cursor)
}
