package models

type Token struct {
	// JWT для заголовка Authorization Bearer
	Token string `json:"token"`
}
