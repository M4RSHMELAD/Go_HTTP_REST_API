package models

import "time"

type Weather struct {
	City        string    `json:"city"`        // Name city
	Temperature float64   `json:"temperature"` // Temperature
	UpdateAt    time.Time `json:"update_at"`   // Update time
}
