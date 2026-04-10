package models

import (
	"time"
)

type Slot struct {
	Id string `json:"id"`
	RoomId string `json:"roomId"`
	// Время начала слота в UTC (ISO 8601, например 2024-06-10T09:00:00Z)
	Start time.Time `json:"start"`
	// Время окончания слота в UTC (ISO 8601, например 2024-06-10T09:30:00Z)
	End time.Time `json:"end"`
}
