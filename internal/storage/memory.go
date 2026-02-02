package storage

import (
	"context"
	"sync"

	"github.com/igorrochap/simple-rate-limiter/internal/bucket"
)

type MemoryStorage struct {
	buckets map[string]*bucket.TokenBucket
	mu      sync.RWMutex
}

func NewMemoryStorage() Storage {
	return &MemoryStorage{
		buckets: make(map[string]*bucket.TokenBucket),
	}
}

func (m *MemoryStorage) GetBucket(ctx context.Context, key string) (*bucket.TokenBucket, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket, exists := m.buckets[key]
	if !exists {
		return nil, nil
	}

	return bucket, nil
}

func (m *MemoryStorage) SaveBucket(ctx context.Context, key string, bucket *bucket.TokenBucket) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.buckets[key] = bucket
	return nil
}

func (m *MemoryStorage) DeleteBucket(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.buckets, key)
	return nil
}
