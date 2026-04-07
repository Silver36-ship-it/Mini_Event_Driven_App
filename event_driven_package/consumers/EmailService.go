package consumers

import (
	"event_driven_project/event_driven_package/model"
	"fmt"
)

type EmailService struct{}

func (email *EmailService) OnOrderPlaced(event model.OrderPlacedEvent) {
	fmt.Printf("EmailService sending confirmation email to user %s\n", event.UserId)
}
