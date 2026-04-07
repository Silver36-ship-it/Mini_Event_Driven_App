package consumers

import (
	"event_driven_project/event_driven_package/model"
	"fmt"
)

type PaymentService struct{}

func (payment *PaymentService) OnOrderPlaced(event model.OrderPlacedEvent) {
	fmt.Printf("PaymentService charging $%.2f for order %s\n", event.Amount, event.OrderId)
}
