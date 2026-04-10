package response

import "booking_service/src/internal/models"

type InlineResponse2012 struct {
	Schedule *models.Schedule `json:"schedule,omitempty"`
}
