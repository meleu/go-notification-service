package main

type NotificationSender interface {
	Send(NotificationPayload)
}

type NotificationPayload struct {
	notificationType string
	userID           int
	message          string
}

func Notify(sender NotificationSender, payload NotificationPayload) error {
	sender.Send(payload)
	return nil
}
