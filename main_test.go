package main

import (
	"log/slog"
	"testing"
	"uber/internal/services"
)

func TestUberDesign(t *testing.T) {

	// for service to service communication => Madiator
	// way to implement using pointer by avoidng cycle is [Back-Reference Pattern]

	m := services.NewMediator("uber")
	m.Init(
		services.NewShipmentService(m),
		services.NewCarrierService(m),
		services.NewBookingService(m),
		services.NewPaymentService(m),
		services.NewNotificationService(m),
	)

	slog.Info(m.Name())

	// create shipment => Builder
	// create diff type of shipment => factory
	// dao => singletone
	t.Run("User create shipment", func(t *testing.T) {

	})

	// for matching carrier algorithm eg cheaper carrier, fastest carrier or nearest carrier => Statergy
	// carrier can be diff type ie FedFx, UPS, Local, each one can have diff API exposed so need adapter => adapter
	// external carrier's will going to call our api, so we need ratelimiter + retry + circuite breaker => proxy
	t.Run("matches carrier & calculate prices", func(t *testing.T) {

	})

	// booking flow having generic steps => Template
	// Multiple independat validations ie weight, isUrgent if yes days are valid or not => Chain of Responsibility
	// booking inlcude states => Created | Confirmed | Assigned | InTransist | Delivered  => State Machine Pattern
	// steps like cancle, undo & rebook need to revert or go ahead action => Command + Moment
	t.Run("User books carrier", func(t *testing.T) {

	})

	// check states valid or not ie state 3 will comes after 2 only => state machine pattern
	t.Run("shipment lifecycle started", func(t *testing.T) {

	})

	// notification => observer pattern
	t.Run("notify user", func(t *testing.T) {

	})

	// Get update from diff carriers => Adapter
	// Get last status but without hitting db/api again & again using cache => Proxy
	t.Run("tracking flow", func(t *testing.T) {
	})

}
