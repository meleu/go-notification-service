package main

import (
	"fmt"
	"sync"
	"time"
)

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

type RateLimitRules struct {
	MaxCount       int
	WindowDuration time.Duration
}

type NotificationService struct {
	sender  NotificationSender
	rules   map[string]RateLimitRules // key: notificationType
	buckets map[string]*TokenBucket   // key: "userID:notificationType"
	mu      sync.RWMutex              // Thread-safe access
}

func NewNotificationService(sender NotificationSender, rules map[string]RateLimitRules) *NotificationService {
	return &NotificationService{
		sender:  sender,
		rules:   rules,
		buckets: make(map[string]*TokenBucket),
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
func (ns *NotificationService) getOrCreateBucket(key string, rule RateLimitRules) *TokenBucket {
	bucket := ns.buckets[key]
	if bucket == nil {
		bucket = NewTokenBucket(rule.MaxCount)
		ns.buckets[key] = bucket
	}
	return bucket
}
