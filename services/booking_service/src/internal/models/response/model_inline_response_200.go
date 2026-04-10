package response

import "booking_service/src/internal/models"

type InlineResponse200 struct {
	Rooms []models.Room `json:"rooms,omitempty"`
}
