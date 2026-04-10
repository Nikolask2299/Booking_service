package body

type RegisterBody struct {
	Email string `json:"email"`
	Password string `json:"password"`
	Role string `json:"role"`
}
