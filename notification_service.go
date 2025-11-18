package main

import (
	"fmt"
	"sync"
	"time"
)

type NotificationSender interface {
	Send(NotificationPayload)
}

type NotificationPayload struct {
	NotificationType string
	UserID           int
	Message          string
}

type RateLimitRules struct {
	NotificationType string
	MaxCount         int
	WindowDuration   time.Duration
}

// tokenBucket holds the state for one user+notification type combination
type tokenBucket struct {
	tokens     float64   // Current tokens available
	lastRefill time.Time // Last time we calculated tokens
}

// ----------------------------------------------------------------------

type NotificationService struct {
	sender  NotificationSender
	rules   map[string]RateLimitRules // key: notificationType
	buckets map[string]*tokenBucket   // key: "userID:notificationType"
	mu      sync.RWMutex              // Thread-safe access
}

func NewNotificationService(sender NotificationSender, rules map[string]RateLimitRules) *NotificationService {
	return &NotificationService{
		sender:  sender,
		rules:   rules,
		buckets: make(map[string]*tokenBucket),
	}
}

func (ns *NotificationService) Notify(payload NotificationPayload) error {
	if ns.isAllowedToSend(payload) {
		ns.sender.Send(payload)
		return nil
	} else {
		return fmt.Errorf(
			"rate limit exceeded for %d:%s notifications",
			payload.UserID,
			payload.NotificationType,
		)
	}
}

func (ns *NotificationService) isAllowedToSend(payload NotificationPayload) bool {
	// Find rate limit rule for this notification type
	rule, exists := ns.rules[payload.NotificationType]
	if !exists {
		// no rule, then allow the notification
		return true
	}

	key := fmt.Sprintf("%d:%s", payload.UserID, payload.NotificationType)
	now := time.Now()

	ns.mu.Lock()
	defer ns.mu.Unlock()

	bucket := ns.buckets[key]
	if bucket == nil {
		// First notification - create bucket with full capacity
		bucket = &tokenBucket{
			tokens:     float64(rule.MaxCount),
			lastRefill: now,
		}
		ns.buckets[key] = bucket
	}

	// Calculate refill rate: MaxCount tokens per WindowDuration
	refillRate := float64(rule.MaxCount) / rule.WindowDuration.Seconds()

	// Refill tokens based on elapsed time
	elapsed := now.Sub(bucket.lastRefill).Seconds()
	bucket.tokens += elapsed * refillRate

	// Cap at maximum capacity
	if bucket.tokens > float64(rule.MaxCount) {
		bucket.tokens = float64(rule.MaxCount)
	}

	bucket.lastRefill = now

	// Check if we have tokens available
	if bucket.tokens >= 1.0 {
		bucket.tokens -= 1.0 // Consume one token
		return true
	}

	return false // Rate limited
}
