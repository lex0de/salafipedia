// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/search/service.go

package search

import (
	"context"
	"fmt"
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
	return s.FindFiltered(ctx, input, mode, cursor, "", "")
}

// FindFiltered accepts only an explicit edition identity and corpus identity.
func (s *Service) FindFiltered(ctx context.Context, input, mode, cursor, edition, corpus string) (catalog.Page, error) {
	return s.FindWithFilters(ctx, input, mode, cursor, edition, corpus, Filters{})
}

// FindWithFilters applies bounded corpus and attribution filters to literal search.
func (s *Service) FindWithFilters(ctx context.Context, input, mode, cursor, edition, corpus string, filters Filters) (catalog.Page, error) {
	q, err := Compile(input, mode)
	if err != nil {
		return catalog.Page{}, err
	}
	if (edition != "" && !catalog.ValidID(edition)) || (corpus != "" && corpus != "quran" && corpus != "hadith" && corpus != "dua" && corpus != "book" && corpus != "fatwa" && corpus != "article") {
		return catalog.Page{}, fmt.Errorf("invalid edition or corpus filter")
	}
	q.Edition, q.Corpus = edition, corpus
	if err := filters.Validate(); err != nil {
		return catalog.Page{}, err
	}
	q.Filters = filters
	return s.Retrieve(ctx, q, cursor)
}

// Retrieve applies the same concurrency and timeout limits to prepared research queries.
func (s *Service) Retrieve(ctx context.Context, q Query, cursor string) (catalog.Page, error) {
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
