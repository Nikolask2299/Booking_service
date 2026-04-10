package body

type RoomsCreateBody struct {
	Name string `json:"name"`
	Description string `json:"description,omitempty"`
	Capacity int32 `json:"capacity,omitempty"`
}
