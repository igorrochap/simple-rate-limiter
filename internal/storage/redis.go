package storage

import (
	"context"

	"github.com/igorrochap/simple-rate-limiter/internal/bucket"
	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage() Storage {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	return &RedisStorage{client: client}
}

func (s *RedisStorage) GetBucket(ctx context.Context, key string) (*bucket.TokenBucket, error) {
	result, err := s.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	tokenBucket, err := bucket.FromJson(result)
	if err != nil {
		return nil, err
	}

	return tokenBucket, nil
}

func (s *RedisStorage) SaveBucket(ctx context.Context, key string, bucket *bucket.TokenBucket) error {
	err := s.client.Set(ctx, key, bucket.Json(), 0).Err()

	return err
}

func (s *RedisStorage) DeleteBucket(ctx context.Context, key string) error {
	_, err := s.client.Del(ctx, key).Result()
	if err != nil {
		return err
	}
	return nil
}

func (s *RedisStorage) Close() error {
	return s.client.Close()
}
