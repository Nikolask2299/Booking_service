package response

import "booking_service/src/internal/models"

type InlineResponse201 struct {
	User *models.User `json:"user,omitempty"`
}
