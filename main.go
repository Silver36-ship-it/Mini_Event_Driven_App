package main

import (
	"event_driven_project/event_driven_package/broker"
	"event_driven_project/event_driven_package/consumers"
	"event_driven_project/event_driven_package/producer"
	"fmt"
)

func main() {

	brokerModel := broker.NewEventBroker()

	orderService := producer.NewOrderService(brokerModel)
	paymentService := consumers.PaymentService{}
	emailService := consumers.EmailService{}
	inventoryService := consumers.InventoryService{}
	shippingService := consumers.ShippingService{}

	brokerModel.Subscribe("order.placed", paymentService.OnOrderPlaced)
	brokerModel.Subscribe("order.placed", emailService.OnOrderPlaced)
	brokerModel.Subscribe("order.placed", inventoryService.OnOrderPlaced)
	brokerModel.Subscribe("order.placed", shippingService.OnOrderPlaced)

	orderService.PlaceOrder("AUG-783", "Frey44", 3600)
	fmt.Println("OrderService is done. It Published and moved on.")
}
