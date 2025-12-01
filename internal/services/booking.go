package services

type BookingService struct {
	m Mediator
}

func NewBookingService(m Mediator,
) *BookingService {
	return &BookingService{
		m: m,
	}
}
