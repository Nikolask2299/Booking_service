package body

type BookingsCreateBody struct {
	SlotId string `json:"slotId"`
	CreateConferenceLink bool `json:"createConferenceLink,omitempty"`
}
