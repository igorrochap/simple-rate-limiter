package bucket

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAllowFiveTimesImediately(t *testing.T) {
	bucket := CreateBucket(5, 1)
	for i := 0; i < 5; i++ {
		assert.True(t, bucket.Allow())
	}
}

func TestBucketRejection(t *testing.T) {
	bucket := CreateBucket(5, 1)
	for i := 0; i < 5; i++ {
		assert.True(t, bucket.Allow())
	}
	assert.False(t, bucket.Allow())
}

func TestBucketRefill(t *testing.T) {
	bucket := CreateBucket(5, 60)
	for i := 0; i < 5; i++ {
		assert.True(t, bucket.Allow())
	}

	assert.False(t, bucket.Allow())

	time.Sleep(2 * time.Second)

	assert.True(t, bucket.Allow())
	assert.True(t, bucket.Allow())
	assert.False(t, bucket.Allow())
}

func TestJsonWithFullBucket(t *testing.T) {
	bucket := CreateBucket(10, 60)

	jsonBytes := bucket.Json()

	var result map[string]interface{}
	err := json.Unmarshal(jsonBytes, &result)
	require.NoError(t, err, "JSON should be valid")

	assert.Contains(t, result, "capacity")
	assert.Contains(t, result, "tokens")
	assert.Contains(t, result, "refill_rate")
	assert.Contains(t, result, "last_refill")

	assert.Equal(t, float64(10), result["capacity"])
	assert.Equal(t, float64(10), result["tokens"])
	assert.Equal(t, float64(60), result["refill_rate"])
}

func TestJsonFieldAccuracy(t *testing.T) {
	fixedTime := time.Date(2024, 6, 15, 10, 30, 45, 0, time.UTC)
	bucket := NewBucket(20, 15.5, 120, fixedTime)

	jsonBytes := bucket.Json()

	var result map[string]interface{}
	err := json.Unmarshal(jsonBytes, &result)
	require.NoError(t, err, "JSON should be valid")

	assert.Equal(t, float64(20), result["capacity"])
	assert.Equal(t, 15.5, result["tokens"])
	assert.Equal(t, float64(120), result["refill_rate"])

	assert.NotEmpty(t, result["last_refill"])
}

func TestJsonAfterTokenConsumption(t *testing.T) {
	bucket := CreateBucket(5, 60)

	bucket.Allow()
	bucket.Allow()
	bucket.Allow()

	jsonBytes := bucket.Json()

	var result map[string]interface{}
	err := json.Unmarshal(jsonBytes, &result)
	require.NoError(t, err, "JSON should be valid")

	assert.Equal(t, float64(5), result["capacity"])
	assert.Equal(t, float64(2), result["tokens"])
}

func TestFromJsonWithValidData(t *testing.T) {
	jsonData := []byte(`{"capacity": 10, "tokens": 7.50, "refill_rate": 60, "last_refill": "2024-06-15T10:30:45Z"}`)

	bucket, err := FromJson(jsonData)

	require.NoError(t, err, "Should parse valid JSON without error")
	require.NotNil(t, bucket, "Bucket should not be nil")

	assert.Equal(t, 10, bucket.capacity)
	assert.Equal(t, 7.50, bucket.tokens)
	assert.Equal(t, 60, bucket.refillRate)
	assert.Equal(t, 2024, bucket.lastRefill.Year())
	assert.Equal(t, time.June, bucket.lastRefill.Month())
	assert.Equal(t, 15, bucket.lastRefill.Day())
}

func TestFromJsonRoundTrip(t *testing.T) {
	original := CreateBucket(20, 120)

	original.Allow()
	original.Allow()
	original.Allow()

	jsonBytes := original.Json()

	restored, err := FromJson(jsonBytes)
	require.NoError(t, err, "Should deserialize successfully")

	assert.Equal(t, original.capacity, restored.capacity)
	assert.Equal(t, original.refillRate, restored.refillRate)
	assert.InDelta(t, original.GetPreciseTokens(), restored.tokens, 0.01, "Tokens should be approximately equal")
}

func TestFromJsonWithFullBucket(t *testing.T) {
	original := CreateBucket(15, 90)
	jsonBytes := original.Json()

	restored, err := FromJson(jsonBytes)
	require.NoError(t, err)

	assert.Equal(t, 15, restored.capacity)
	assert.InDelta(t, float64(15), restored.tokens, 0.01)
	assert.Equal(t, 90, restored.refillRate)
}

func TestFromJsonWithEmptyBucket(t *testing.T) {
	fixedTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	original := NewBucket(5, 0.0, 60, fixedTime)
	jsonBytes := original.Json()

	restored, err := FromJson(jsonBytes)
	require.NoError(t, err)

	assert.Equal(t, 5, restored.capacity)
	assert.Equal(t, 0.0, restored.tokens)
	assert.Equal(t, 60, restored.refillRate)
}

func TestFromJsonWithInvalidTimeFormat(t *testing.T) {
	testCases := []struct {
		name     string
		jsonData string
	}{
		{"Invalid time format", `{"capacity": 10, "tokens": 5.00, "refill_rate": 60, "last_refill": "invalid-time"}`},
		{"Wrong time format", `{"capacity": 10, "tokens": 5.00, "refill_rate": 60, "last_refill": "2024-01-01 12:00:00 +0000 UTC"}`},
		{"Empty time", `{"capacity": 10, "tokens": 5.00, "refill_rate": 60, "last_refill": ""}`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			bucket, err := FromJson([]byte(tc.jsonData))

			assert.Error(t, err, "Should return error for invalid time format")
			assert.Nil(t, bucket, "Bucket should be nil on error")
			assert.Contains(t, err.Error(), "failed to parse last_refill time")
		})
	}
}

func TestFromJsonPreservesState(t *testing.T) {
	fixedTime := time.Date(2024, 12, 25, 15, 30, 0, 0, time.UTC)
	original := NewBucket(50, 23.45, 150, fixedTime)

	jsonBytes := original.Json()
	restored, err := FromJson(jsonBytes)

	require.NoError(t, err)

	assert.Equal(t, original.capacity, restored.capacity)
	assert.InDelta(t, original.tokens, restored.tokens, 0.01)
	assert.Equal(t, original.refillRate, restored.refillRate)
	assert.WithinDuration(t, original.lastRefill, restored.lastRefill, time.Millisecond)
}
