package model

import "time"

type Base struct {
	ID        uint      `gorm:"primaryKey;column:ID" json:"id"`
	CreatedAt time.Time `gorm:"column:CREATED_AT" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:UPDATED_AT" json:"updated_at"`
}
