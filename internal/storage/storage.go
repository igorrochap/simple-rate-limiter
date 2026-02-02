package storage

import (
	"context"

	"github.com/igorrochap/simple-rate-limiter/internal/bucket"
)

type Storage interface {
	GetBucket(ctx context.Context, key string) (*bucket.TokenBucket, error)
	SaveBucket(ctx context.Context, key string, bucket *bucket.TokenBucket) error
	DeleteBucket(ctx context.Context, key string) error
}
