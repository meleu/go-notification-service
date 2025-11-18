package main

type NotificationSender interface {
	Send(NotificationPayload)
}

type NotificationPayload struct {
	notificationType string
	userID           int
	message          string
}

type NotificationService struct {
	sender NotificationSender
}

func NewNotificationService(sender NotificationSender) *NotificationService {
	return &NotificationService{
		sender: sender,
	}
}

func (ns NotificationService) Notify(payload NotificationPayload) error {
	// if isAllowedToSend(payload.notificationType, payload.userId) ...
	ns.sender.Send(payload)
	return nil
	// else
	//   return fmt.Errorln("Rejected notification: %v", payload)
}
