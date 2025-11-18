package main

import (
	"testing"
	"time"
)

type SpySender struct {
	Calls int
}

func (s *SpySender) Send(payload NotificationPayload) {
	s.Calls++
}

type NotificationTest struct {
	testName     string
	payloads     []NotificationPayload
	rules        map[string]RateLimitRules
	wantSent     int
	wantRejected int
}

func TestNotificationService(t *testing.T) {
	notificationTests := []NotificationTest{
		{
			testName: "send a single notification",
			payloads: []NotificationPayload{
				{"news", 123, "news 1"},
			},
			wantSent: 1,
		},
		{
			testName: "send multiple notification types to the same user",
			payloads: []NotificationPayload{
				{"news", 123, "news 1"},
				{"status", 123, "status update 1"},
				{"marketing", 123, "buy now 1"},
			},
			wantSent: 3,
		},
		{
			testName: "News rule: 1 notification per day. Try 2 notifications, only the 1st succeeds",
			payloads: []NotificationPayload{
				{"news", 123, "news 1"},
				{"news", 123, "news 2"},
			},
			rules: map[string]RateLimitRules{
				"news": {1, 24 * time.Hour},
			},
			wantSent:     1,
			wantRejected: 1,
		},
		{
			testName: "Status rule: 2 notifications per minute. Try 3 notifications, only the first 2 succeed",
			payloads: []NotificationPayload{
				{"status", 123, "status update 1"},
				{"status", 123, "status update 2"},
				{"status", 123, "status update 3"},
			},
			rules: map[string]RateLimitRules{
				"status": {2, 1 * time.Minute},
			},
			wantSent:     2,
			wantRejected: 1,
		},
	}

	for _, nt := range notificationTests {
		t.Run(nt.testName, func(tt *testing.T) {
			assertNotifications(tt, nt)
		})
	}
}

func assertNotifications(t testing.TB, nt NotificationTest) {
	t.Helper()
	sender := &SpySender{}
	service := NewNotificationService(sender, nt.rules)

	gotRejected := 0
	for _, payload := range nt.payloads {
		err := service.Notify(payload)
		if err != nil {
			gotRejected++
		}
	}

	gotSent := sender.Calls
	if gotSent != nt.wantSent {
		t.Errorf("expected %d send calls, got %d", nt.wantSent, gotSent)
	}

	if gotRejected != nt.wantRejected {
		t.Errorf("expected %d rejected, got %d", nt.wantRejected, gotRejected)
	}
}
