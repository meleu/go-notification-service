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

// MockTimeProvider allows manual control of time for testing
type MockTimeProvider struct {
	currentTime time.Time
}

func (m *MockTimeProvider) Now() time.Time {
	return m.currentTime
}

func (m *MockTimeProvider) Advance(duration time.Duration) {
	m.currentTime = m.currentTime.Add(duration)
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

func TestStatusRateLimitWithTimeAdvancement(t *testing.T) {
	t.Run(
		"Status rule: 2 notifications per minute. Try 4 notifications, only the first 2 succeed. A 5th one comes after a minute and succeeds",
		func(t *testing.T) {
			// Setup
			sender := &SpySender{}
			mockTime := &MockTimeProvider{currentTime: time.Now()}
			rules := map[string]RateLimitRules{
				"status": {2, 1 * time.Minute},
			}
			service := NewNotificationServiceWithTimeProvider(sender, rules, mockTime)

			// Test initial burst
			payloads := []NotificationPayload{
				{"status", 123, "status update 1"},
				{"status", 123, "status update 2"},
				{"status", 123, "status update 3"},
				{"status", 123, "status update 4"},
			}

			for _, payload := range payloads {
				_ = service.Notify(payload)
				// no assertions of sent/rejected notifications because
				// such behavior is already validated in other tests.
			}

			// Advance time by 1 minute
			mockTime.Advance(1 * time.Minute)

			// Send a new notification - should succeed
			err := service.Notify(NotificationPayload{"status", 123, "status update 5"})
			if err != nil {
				t.Errorf("expected the new notification to succeed after 1 minute, but got error: %v", err)
			}
			if sender.Calls != 3 {
				t.Errorf("expected 3 total send calls, got %d", sender.Calls)
			}
		},
	)
}
