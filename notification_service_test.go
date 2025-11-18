package main

import (
	"testing"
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
	rules        []RateLimitRules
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
	}

	for _, nt := range notificationTests {
		assertNotifications(t, nt)
	}
}

func assertNotifications(t testing.TB, nt NotificationTest) {
	t.Helper()
	sender := &SpySender{}
	service := NewNotificationService(sender, nt.rules)

	for _, payload := range nt.payloads {
		err := service.Notify(payload)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	}

	gotSent := sender.Calls
	if gotSent != nt.wantSent {
		t.Errorf("expected %d send calls, got %d", gotSent, nt.wantSent)
	}
}
