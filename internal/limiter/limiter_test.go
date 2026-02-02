package limiter

import (
	"testing"
	"time"

	"github.com/igorrochap/simple-rate-limiter/internal/storage"
	"github.com/stretchr/testify/assert"
)

func TestNewUserStartsWithFullCapacity(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 10, 60)

	response, err := rl.CheckLimit(t.Context(), "192.168.1.1")

	assert.NoError(t, err)
	assert.True(t, response.Allowed)
	assert.Equal(t, 10, response.Limit)
	assert.Equal(t, 9, response.Remaining)
	assert.Equal(t, time.Duration(0), response.RetryAfter)
}

func TestMultipleRequestsConsumeTokens(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 5, 60)

	ip := "192.168.1.2"

	for i := 0; i < 5; i++ {
		response, err := rl.CheckLimit(t.Context(), ip)
		assert.NoError(t, err)
		assert.True(t, response.Allowed)
		assert.Equal(t, 5-i-1, response.Remaining)
	}

	response, err := rl.CheckLimit(t.Context(), ip)
	assert.NoError(t, err)
	assert.False(t, response.Allowed)
	assert.Equal(t, 0, response.Remaining)
	assert.NotEqual(t, time.Duration(0), response.RetryAfter)
}

func TestRateLimitedResponseContainsCorrectMetadata(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 3, 60)

	ip := "192.168.1.3"

	for i := 0; i < 3; i++ {
		rl.CheckLimit(t.Context(), ip)
	}

	response, err := rl.CheckLimit(t.Context(), ip)

	assert.NoError(t, err)
	assert.False(t, response.Allowed)
	assert.Equal(t, 3, response.Limit)
	assert.Equal(t, 0, response.Remaining)

	expectedRetryAfter := 1 * time.Second
	assert.InDelta(t, expectedRetryAfter, response.RetryAfter, float64(10*time.Millisecond))
}

func TestRetryAfterCalculationFor60TokensPerMinute(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 1, 60)

	ip := "192.168.1.10"
	rl.CheckLimit(t.Context(), ip)

	response, err := rl.CheckLimit(t.Context(), ip)

	assert.NoError(t, err)
	assert.False(t, response.Allowed)
	assert.InDelta(t, 1*time.Second, response.RetryAfter, float64(10*time.Millisecond))
}

func TestRetryAfterCalculationFor30TokensPerMinute(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 1, 30)

	ip := "192.168.1.11"
	rl.CheckLimit(t.Context(), ip)

	response, err := rl.CheckLimit(t.Context(), ip)

	assert.NoError(t, err)
	assert.False(t, response.Allowed)
	assert.InDelta(t, 2*time.Second, response.RetryAfter, float64(10*time.Millisecond))
}

func TestRetryAfterCalculationFor120TokensPerMinute(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 1, 120)

	ip := "192.168.1.12"
	rl.CheckLimit(t.Context(), ip)

	response, err := rl.CheckLimit(t.Context(), ip)

	assert.NoError(t, err)
	assert.False(t, response.Allowed)
	assert.InDelta(t, 500*time.Millisecond, response.RetryAfter, float64(10*time.Millisecond))
}

func TestRetryAfterCalculationFor1TokenPerMinute(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 1, 1)

	ip := "192.168.1.13"
	rl.CheckLimit(t.Context(), ip)

	response, err := rl.CheckLimit(t.Context(), ip)

	assert.NoError(t, err)
	assert.False(t, response.Allowed)
	assert.InDelta(t, 60*time.Second, response.RetryAfter, float64(10*time.Millisecond))
}

func TestTokensRefillOverTime(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 5, 120)

	ip := "192.168.1.4"

	for i := 0; i < 5; i++ {
		response, _ := rl.CheckLimit(t.Context(), ip)
		assert.True(t, response.Allowed)
	}

	response, _ := rl.CheckLimit(t.Context(), ip)
	assert.False(t, response.Allowed)

	time.Sleep(1 * time.Second)

	for i := 0; i < 2; i++ {
		response, err := rl.CheckLimit(t.Context(), ip)
		assert.NoError(t, err)
		assert.True(t, response.Allowed)
	}

	response, _ = rl.CheckLimit(t.Context(), ip)
	assert.False(t, response.Allowed)
}

func TestMultipleUsersHaveIsolatedBuckets(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 3, 60)

	ip1 := "192.168.1.5"
	ip2 := "192.168.1.6"

	for i := 0; i < 3; i++ {
		rl.CheckLimit(t.Context(), ip1)
	}

	response1, _ := rl.CheckLimit(t.Context(), ip1)
	assert.False(t, response1.Allowed)

	response2, _ := rl.CheckLimit(t.Context(), ip2)
	assert.True(t, response2.Allowed)
	assert.Equal(t, 2, response2.Remaining)
}

func TestConcurrentRequestsAreThreadSafe(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 100, 6000)

	ip := "192.168.1.7"

	done := make(chan bool, 100)
	for i := 0; i < 100; i++ {
		go func() {
			rl.CheckLimit(t.Context(), ip)
			done <- true
		}()
	}

	for i := 0; i < 100; i++ {
		<-done
	}

	response, _ := rl.CheckLimit(t.Context(), ip)
	assert.False(t, response.Allowed)
	assert.Equal(t, 0, response.Remaining, "Race condition detected - tokens not properly consumed")
}

func TestPartialTokenRefill(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 10, 60)

	ip := "192.168.1.8"

	for i := 0; i < 5; i++ {
		rl.CheckLimit(t.Context(), ip)
	}

	time.Sleep(500 * time.Millisecond)

	for i := 0; i < 5; i++ {
		response, _ := rl.CheckLimit(t.Context(), ip)
		assert.True(t, response.Allowed, "Request %d should be allowed with partial refill", i+1)
	}

	response, _ := rl.CheckLimit(t.Context(), ip)
	assert.False(t, response.Allowed)
}

func TestTokensDontExceedMaxCapacity(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 5, 6000)

	ip := "192.168.1.9"

	rl.CheckLimit(t.Context(), ip)

	time.Sleep(100 * time.Millisecond)

	successCount := 0
	for i := 0; i < 10; i++ {
		response, _ := rl.CheckLimit(t.Context(), ip)
		if response.Allowed {
			successCount++
		}
	}

	assert.Equal(t, 5, successCount, "Tokens exceeded capacity")
}

func TestStorageSavesPersistsBucketState(t *testing.T) {
	store := storage.NewMemoryStorage()
	rl := NewRateLimiter(store, 10, 60)

	ip := "192.168.1.20"

	for i := 0; i < 3; i++ {
		rl.CheckLimit(t.Context(), ip)
	}

	response, err := rl.CheckLimit(t.Context(), ip)
	assert.NoError(t, err)
	assert.Equal(t, 6, response.Remaining)
}
