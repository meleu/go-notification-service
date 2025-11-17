package main

import "testing"

type SpySender struct {
	Calls int
}

func (s *SpySender) Send(payload NotificationPayload) {
	s.Calls++
}

func TestNotificationService(t *testing.T) {
	t.Run("send a single notification", func(t *testing.T) {
		sender := &SpySender{}
		payload := NotificationPayload{"news", 123, "news 1"}

		err := Notify(sender, payload)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		wantSendCalls := 1
		gotSendCalls := sender.Calls

		if gotSendCalls != wantSendCalls {
			t.Errorf("expected %d send calls, got %d", wantSendCalls, gotSendCalls)
		}
	})

	t.Run("send multiple notification types to the same user", func(t *testing.T) {
		sender := &SpySender{}
		payloads := []NotificationPayload{
			{"news", 123, "news 1"},
			{"status", 123, "status update 1"},
			{"marketing", 123, "buy now 1"},
		}

		for _, payload := range payloads {
			err := Notify(sender, payload)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		}

		wantSendCalls := 3
		gotSendCalls := sender.Calls

		if gotSendCalls != wantSendCalls {
			t.Errorf("expected %d send calls, got %d", wantSendCalls, gotSendCalls)
		}
	})
}
