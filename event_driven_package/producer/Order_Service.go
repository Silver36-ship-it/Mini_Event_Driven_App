package producer

import (
	"event_driven_project/event_driven_package/broker"
	"event_driven_project/event_driven_package/model"
	"fmt"
	"time"
)

type OrderService struct {
	broker *broker.EventBroker
}

func NewOrderService(broker *broker.EventBroker) *OrderService {
	return &OrderService{broker: broker}
}

func (order *OrderService) PlaceOrder(orderID, userID string, amount float64) {
	fmt.Printf("Order %s placed by %s for $%.2f\n", orderID, userID, amount)

	event := model.OrderPlacedEvent{
		OrderId:     orderID,
		UserId:      userID,
		Amount:      amount,
		TimeCreated: time.Now(),
	}

	order.broker.Publish("order.placed", event)
}
