package models

import (
	"time"
)

type Room struct {
	Id string `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"column:name;not null"`
	Description string `json:"description,omitempty" gorm:"column:description;not null"`
	Capacity int32 `json:"capacity,omitempty" gorm:"column:capacity;not null"`
	CreatedAt time.Time `json:"createdAt,omitempty" gorm:"column:created_at;not null"`
}
