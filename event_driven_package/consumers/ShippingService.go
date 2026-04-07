package consumers

import (
	"event_driven_project/event_driven_package/model"
	"fmt"
)

type ShippingService struct{}

func (shipping *ShippingService) OnOrderPlaced(event model.OrderPlacedEvent) {
	fmt.Printf("ShippingService sending order %s\n", event.OrderId)
}
