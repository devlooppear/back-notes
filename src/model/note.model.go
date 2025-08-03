package model

type Note struct {
	Base
	Title       string `gorm:"column:TITLE;not null" json:"title"`
	Description string `gorm:"column:DESCRIPTION" json:"description"`
	Pinned      bool   `gorm:"column:PINNED;default:false" json:"pinned"`
	ClientID    uint   `gorm:"column:CLIENT_ID;not null" json:"client_id"`
}
