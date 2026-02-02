package limiter

import (
	"context"
	"time"

	"github.com/igorrochap/simple-rate-limiter/internal/bucket"
	"github.com/igorrochap/simple-rate-limiter/internal/storage"
)

type RateLimiter struct {
	storage  storage.Storage
	capacity int
	rate     int
}

type Response struct {
	Allowed    bool
	Remaining  int
	Limit      int
	RetryAfter time.Duration
}

func NewRateLimiter(storage storage.Storage, capacity int, rate int) *RateLimiter {
	return &RateLimiter{
		storage:  storage,
		capacity: capacity,
		rate:     rate,
	}
}

func (rl *RateLimiter) CheckLimit(ctx context.Context, ip string) (*Response, error) {
	tokenBucket, _ := rl.storage.GetBucket(ctx, ip)
	if tokenBucket == nil {
		tokenBucket = bucket.CreateBucket(rl.capacity, rl.rate)
	}

	reqAllowed := tokenBucket.Allow()
	var retryAfter time.Duration
	if !reqAllowed {
		currentTokens := tokenBucket.GetPreciseTokens()
		retryAfter = rl.calculateRetryAfter(currentTokens)
	}

	if err := rl.storage.SaveBucket(ctx, ip, tokenBucket); err != nil {
		return nil, err
	}

	return &Response{
		Allowed:    reqAllowed,
		Remaining:  tokenBucket.GetTokens(),
		Limit:      rl.capacity,
		RetryAfter: retryAfter,
	}, nil
}

func (rl *RateLimiter) calculateRetryAfter(currentTokens float64) time.Duration {
	tokensNeeded := 1.0 - currentTokens

	if tokensNeeded <= 0 {
		return 0
	}

	ratePerSecond := float64(rl.rate) / 60.0
	secondsNeeded := tokensNeeded / ratePerSecond

	return time.Duration(secondsNeeded * float64(time.Second))
}
