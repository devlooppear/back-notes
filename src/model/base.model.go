package model

import "time"

type Base struct {
	ID        uint      `gorm:"premaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
