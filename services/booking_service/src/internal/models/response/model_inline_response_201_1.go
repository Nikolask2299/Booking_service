package response

import "booking_service/src/internal/models"

type InlineResponse2011 struct {
	Room *models.Room `json:"room,omitempty"`
}
