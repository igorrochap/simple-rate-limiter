package bucket

import (
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"time"
)

type TokenBucket struct {
	capacity   int
	tokens     float64
	refillRate int
	lastRefill time.Time
	mu         sync.Mutex
}

func CreateBucket(capacity int, rate int) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     float64(capacity),
		refillRate: rate,
		lastRefill: time.Now(),
	}
}

func NewBucket(capacity int, tokens float64, rate int, lastRefill time.Time) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     tokens,
		refillRate: rate,
		lastRefill: lastRefill,
	}
}

func FromJson(jsonBucket []byte) (*TokenBucket, error) {
	var jsonData struct {
		Capacity   int     `json:"capacity"`
		Tokens     float64 `json:"tokens"`
		RefillRate int     `json:"refill_rate"`
		LastRefill string  `json:"last_refill"`
	}

	if err := json.Unmarshal(jsonBucket, &jsonData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	lastRefill, err := time.Parse(time.RFC3339Nano, jsonData.LastRefill)
	if err != nil {
		return nil, fmt.Errorf("failed to parse last_refill time: %w", err)
	}

	return &TokenBucket{
		capacity:   jsonData.Capacity,
		tokens:     jsonData.Tokens,
		refillRate: jsonData.RefillRate,
		lastRefill: lastRefill,
	}, nil
}

func (b *TokenBucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.refill()

	if b.tokens < 1 {
		return false
	}

	b.consumeToken()
	return true
}

func (b *TokenBucket) refill() {
	tokensToAdd := b.elapsedTime() * b.refillRateInSeconds()
	b.tokens = math.Min(b.tokens+tokensToAdd, float64(b.capacity))
	b.lastRefill = time.Now()
}

func (b *TokenBucket) elapsedTime() float64 {
	now := time.Now()
	return now.Sub(b.lastRefill).Seconds()
}

func (b *TokenBucket) refillRateInSeconds() float64 {
	return float64(b.refillRate) / 60
}

func (b *TokenBucket) consumeToken() {
	b.tokens -= 1
}

func (b *TokenBucket) GetTokens() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	return int(b.tokens)
}

func (b *TokenBucket) GetPreciseTokens() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.tokens
}

func (b *TokenBucket) Json() []byte {
	jsonString := fmt.Sprintf(`{"capacity": %d, "tokens": %.2f, "refill_rate": %d, "last_refill": "%s"}`, b.capacity, b.tokens, b.refillRate, b.lastRefill.Format(time.RFC3339Nano))

	return []byte(jsonString)
}
