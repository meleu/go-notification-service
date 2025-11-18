// Package notificationpkg provides a thread-safe notification service with
// rate limiting capabilities. It enforces configurable rate limits per
// notification type and per user (userID) using a token bucket algorithm,
// ensuring recipients are protected from receiving too many notifications
// within specified time windows.
package notificationservice

import (
	"fmt"
	"sync"
	"time"
)

// ----------------------------------------------------------------------
// code created to allow mocking time passing
// ----------------------------------------------------------------------

// TimeProvider allows injecting time for testing
type TimeProvider interface {
	Now() time.Time
}

// RealTimeProvider uses actual system time
type RealTimeProvider struct{}

func (r *RealTimeProvider) Now() time.Time {
	return time.Now()
}

// ----------------------------------------------------------------------

// NotificationSender is the interface used to send notifications. The function
// responsible to send the email notifications must satisfy this interface.
type NotificationSender interface {
	Send(NotificationPayload)
}

type NotificationPayload struct {
	NotificationType string
	UserID           int
	Message          string
}

// RateLimitRule defines rate limiting constraints.
// It specifies the maximum number of notifications (MaxCount) that can be sent
// within a sliding time window (WindowDuration).
// Example: `MaxCount=2` and `WindowDuration=1*time.Minute` allows at
// most 2 notifications per minute.
type RateLimitRule struct {
	MaxCount       int
	WindowDuration time.Duration
}

// NotificationService manages the sending of notifications with rate
// limiting protection. It enforces rate limits per notification type and
// per user, ensuring recipients don't receive too many notifications in a
// given time window.
// The service uses a token bucket algorithm to track and enforce rate limits
// for each unique (userID, notificationType) pair.
// All operations are thread-safe.
type NotificationService struct {
	sender       NotificationSender
	rules        map[string]RateLimitRule // key: notificationType
	buckets      map[string]*TokenBucket  // key: "userID:notificationType"
	timeProvider TimeProvider             // For testable time
	mu           sync.RWMutex             // Thread-safe access
}

func NewNotificationService(sender NotificationSender, rules map[string]RateLimitRule) *NotificationService {
	return NewNotificationServiceWithTimeProvider(sender, rules, &RealTimeProvider{})
}

func NewNotificationServiceWithTimeProvider(sender NotificationSender, rules map[string]RateLimitRule, timeProvider TimeProvider) *NotificationService {
	return &NotificationService{
		sender:       sender,
		rules:        rules,
		buckets:      make(map[string]*TokenBucket),
		timeProvider: timeProvider,
	}
}

func (ns *NotificationService) Notify(payload NotificationPayload) error {
	if !ns.isAllowedToSend(payload) {
		return fmt.Errorf(
			"rate limit exceeded for %d:%s notifications",
			payload.UserID, payload.NotificationType,
		)
	}

	ns.sender.Send(payload)
	return nil
}

func (ns *NotificationService) isAllowedToSend(payload NotificationPayload) bool {
	// get rate limit rule for this notification type
	rule, exists := ns.rules[payload.NotificationType]
	if !exists { // no rule, then allow the notification
		return true
	}

	ns.mu.Lock()
	defer ns.mu.Unlock()

	bucketKey := fmt.Sprintf("%d:%s", payload.UserID, payload.NotificationType)
	bucket := ns.getOrCreateBucket(bucketKey, rule)
	bucket.refill(rule.MaxCount, rule.WindowDuration)
	return bucket.consume()
}

// getOrCreateBucket retrieves an existing bucket or creates a new one with full capacity
func (ns *NotificationService) getOrCreateBucket(key string, rule RateLimitRule) *TokenBucket {
	bucket := ns.buckets[key]
	if bucket == nil {
		bucket = newTokenBucketWithTimeProvider(rule.MaxCount, ns.timeProvider)
		ns.buckets[key] = bucket
	}
	return bucket
}
