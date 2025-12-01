package services

type PaymentService struct {
	m Mediator
}

func NewPaymentService(m Mediator) *PaymentService {
	return &PaymentService{
		m: m,
	}
}
