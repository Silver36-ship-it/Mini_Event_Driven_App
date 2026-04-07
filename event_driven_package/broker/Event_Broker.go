package broker

import (
	"event_driven_project/event_driven_package/model"
	"fmt"
	"sync"
)

type EventHandler func(event model.OrderPlacedEvent)

type EventBroker struct {
	mu       sync.Mutex
	handlers map[string][]EventHandler
}

func NewEventBroker() *EventBroker {
	return &EventBroker{
		handlers: make(map[string][]EventHandler),
	}
}

func (broker *EventBroker) Subscribe(eventType string, handler EventHandler) {
	broker.mu.Lock()
	defer broker.mu.Unlock()
	broker.handlers[eventType] = append(broker.handlers[eventType], handler)
}

func (broker *EventBroker) Publish(eventType string, event model.OrderPlacedEvent) {
	broker.mu.Lock()
	handlers := broker.handlers[eventType]
	broker.mu.Unlock()

	fmt.Printf("Broker received event: \"%s\" - notifying %d subscribers", eventType, len(handlers))

	var wg sync.WaitGroup
	for _, handler := range handlers {
		wg.Add(1)
		go func(h EventHandler) {
			defer wg.Done()
			h(event)

		}(handler)
	}
	wg.Wait()
}
