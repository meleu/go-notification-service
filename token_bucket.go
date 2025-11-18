package notificationservice

import "time"

// TokenBucket implements the token bucket algorithm for rate limiting.
type TokenBucket struct {
	// tokens needs to be a float so we can refill "smoothly"
	// (consuption still happens with integer units)
	tokens       float64
	lastRefill   time.Time
	timeProvider TimeProvider // For testable time
}

// NewTokenBucket creates a new bucket with full capacity
func NewTokenBucket(maxCapacity int) *TokenBucket {
	return newTokenBucketWithTimeProvider(maxCapacity, &RealTimeProvider{})
}

// newTokenBucketWithTimeProvider was created only to allow mocking time passing.
func newTokenBucketWithTimeProvider(maxCapacity int, timeProvider TimeProvider) *TokenBucket {
	return &TokenBucket{
		tokens:       float64(maxCapacity),
		lastRefill:   timeProvider.Now(),
		timeProvider: timeProvider,
	}
}

// refill adds tokens to the bucket based on elapsed time since last refill
func (tb *TokenBucket) refill(maxCount int, windowDuration time.Duration) {
	// Calculate refill rate: MaxCount tokens per WindowDuration
	refillRate := float64(maxCount) / windowDuration.Seconds()
	now := tb.timeProvider.Now()

	// Refill tokens based on elapsed time
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * refillRate

	// Cap at maximum capacity
	if tb.tokens > float64(maxCount) {
		tb.tokens = float64(maxCount)
	}

	tb.lastRefill = now
}

// consume attempts to consume one token from the bucket
func (tb *TokenBucket) consume() bool {
	if tb.tokens >= 1.0 {
		tb.tokens -= 1.0 // Consume one token
		return true
	}
	return false // Rate limited
}
