package consumers

import (
	"event_driven_project/event_driven_package/model"
	"fmt"
)

type InventoryService struct{}

func (inventory *InventoryService) OnOrderPlaced(event model.OrderPlacedEvent) {
	fmt.Printf("InventoryService reducing stock for oder %s\n", event.OrderId)
}
