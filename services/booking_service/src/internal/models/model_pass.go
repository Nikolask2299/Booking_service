package models


type Password struct {
	Id string `json:"email" gorm:"column:id"`
	Password string `json:"password" gorm:"column:password; not null"`
}