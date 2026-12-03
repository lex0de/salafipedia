// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/availability_cache.go

package store

import (
	"context"
	"errors"
	"sync"
)

// The shared service lock excludes catalogue writers. The key also tracks clock
// transitions, including transitions that do not advance catalogue generation.
type availabilityKey struct {
	generation int64
	providers  string
	registry   string
}

type availabilityCache[T any] struct {
	once  sync.Once
	lock  chan struct{}
	key   availabilityKey
	value T
	valid bool
}

func (s *Store) availabilityKey(ctx context.Context, registry string) (availabilityKey, error) {
	key := availabilityKey{registry: registry}
	err := s.db.QueryRowContext(ctx, `SELECT generation,coalesce((
		SELECT group_concat(source_id||':'||version||':'||valid_until||':'||
			(valid_until>strftime('%Y-%m-%dT%H:%M:%SZ','now'))||':'||
			(valid_until>=strftime('%Y-%m-%dT%H:%M:%SZ','now','+4 hours'))||':'||
			EXISTS(SELECT 1 FROM restore_provider_rechecks p WHERE p.source_id=checks.source_id))
		FROM (SELECT source_id,version,valid_until FROM source_checks ORDER BY source_id) checks
	),'') FROM library_state WHERE id=1`).Scan(&key.generation, &key.providers)
	return key, err
}

func getAvailability[T any](ctx context.Context, s *Store, cache *availabilityCache[T], registry string, read func(context.Context) (T, error)) (T, error) {
	if s.write {
		return read(ctx)
	}
	var empty T
	cache.once.Do(func() { cache.lock = make(chan struct{}, 1) })
	select {
	case cache.lock <- struct{}{}:
		defer func() { <-cache.lock }()
	case <-ctx.Done():
		return empty, ctx.Err()
	}
	for {
		key, err := s.availabilityKey(ctx, registry)
		if err != nil {
			return empty, err
		}
		if cache.valid && cache.key == key {
			return cache.value, nil
		}
		value, err := read(ctx)
		if err != nil {
			return empty, err
		}
		final, err := s.availabilityKey(ctx, registry)
		if err != nil {
			return empty, err
		}
		if key == final {
			cache.key, cache.value, cache.valid = key, value, true
			return value, nil
		}
		// Retry if the provider state crossed a boundary while calculating counts.
	}
}

type sourceReadability struct {
	status  string
	enabled bool
	count   int
}

type catalogueReadability struct {
	total   int
	sources map[string]sourceReadability
}

func (s *Store) catalogueReadability(ctx context.Context) (catalogueReadability, error) {
	return getAvailability(ctx, s, &s.catalogueCache, "", s.readCatalogueReadability)
}

func (s *Store) readCatalogueReadability(ctx context.Context) (catalogueReadability, error) {
	result := catalogueReadability{sources: map[string]sourceReadability{}}
	rows, err := s.db.QueryContext(ctx, query("source-runtime"))
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var id string
		var source sourceReadability
		if err := rows.Scan(&id, &source.status, &source.enabled, &source.count); err != nil {
			return result, errors.Join(err, rows.Close())
		}
		result.sources[id] = source
		result.total += source.count
	}
	return result, errors.Join(rows.Err(), rows.Close())
}
