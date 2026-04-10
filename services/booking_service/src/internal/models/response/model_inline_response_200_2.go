package response

import (
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/body"
)

type InlineResponse2002 struct {
	Bookings []models.Booking `json:"bookings,omitempty"`
	Pagination *body.Pagination `json:"pagination,omitempty"`
}
