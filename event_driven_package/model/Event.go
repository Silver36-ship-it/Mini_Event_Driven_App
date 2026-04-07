package model

import "time"

type OrderPlacedEvent struct {
	OrderId     string
	UserId      string
	Amount      float64
	TimeCreated time.Time
}
