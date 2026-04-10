package response

import "booking_service/src/internal/models"

type InlineResponse2001 struct {
	Slots []models.Slot `json:"slots,omitempty"`
}
