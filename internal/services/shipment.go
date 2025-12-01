package services

type ShipmentService struct {
	m Mediator
}

func NewShipmentService(m Mediator) *ShipmentService {
	return &ShipmentService{
		m: m,
	}
}
