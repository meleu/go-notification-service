package main

import "time"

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

// ----------------------------------------------------------------------

type NotificationService struct {
	sender NotificationSender
	rules  []RateLimitRules
}

func NewNotificationService(sender NotificationSender, rules []RateLimitRules) *NotificationService {
	return &NotificationService{
		sender: sender,
		rules:  rules,
	}
}

func (ns NotificationService) Notify(payload NotificationPayload) error {
	// if isAllowedToSend(payload.notificationType, payload.userId) ...
	ns.sender.Send(payload)
	return nil
	// else
	//   return fmt.Errorln("Rejected notification: %v", payload)
}
