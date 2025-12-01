package services

type NotificationService struct {
	m Mediator
}

func NewNotificationService(m Mediator) *NotificationService {
	return &NotificationService{
		m: m,
	}
}
