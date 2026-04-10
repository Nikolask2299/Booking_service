package response

import "booking_service/src/internal/models"

type InlineResponse2013 struct {
	Booking *models.Booking `json:"booking,omitempty"`
}
