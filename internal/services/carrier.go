package services

type CarrierService struct {
	m Mediator
}

func NewCarrierService(m Mediator) *CarrierService {
	return &CarrierService{m: m}
}
