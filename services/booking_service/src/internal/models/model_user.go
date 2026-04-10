package models

import (
	"time"
)

type User struct {
	Id string `json:"id" gorm:"primaryKey"`
	Email string `json:"email" gorm:"column:email;not null"`
	Role string `json:"role" gorm:"column:role;not null"`
	CreatedAt time.Time `json:"createdAt,omitempty" gorm:"column:created_at;not null"`
}
