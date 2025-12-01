package services

type Mediator interface {
	Notify(event string, payload any)
	Name() string
}

type mediator struct {
	ShipmentService     *ShipmentService
	CarrierService      *CarrierService
	BookingService      *BookingService
	PaymentService      *PaymentService
	NotificationService *NotificationService

	name string
}

func NewMediator(name string) *mediator {
	return &mediator{
		name: name,
	}
}

func (m *mediator) Init(
	ShipmentService *ShipmentService,
	CarrierService *CarrierService,
	BookingService *BookingService,
	PaymentService *PaymentService,
	NotificationService *NotificationService,
) {
	m.ShipmentService = ShipmentService
	m.CarrierService = CarrierService
	m.BookingService = BookingService
	m.PaymentService = PaymentService
	m.NotificationService = NotificationService
}

func (m *mediator) Notify(event string, payload any) {

}

func (m *mediator) Name() string {
	return m.name
}
