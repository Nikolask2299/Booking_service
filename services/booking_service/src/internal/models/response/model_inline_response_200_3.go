package response

import "booking_service/src/internal/models"

type InlineResponse2003 struct {
	Bookings []models.Booking `json:"bookings,omitempty"`
}
