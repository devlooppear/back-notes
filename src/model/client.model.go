package model

type Client struct {
	Base
	Username string `gorm:"unique;not null;column:USERNAME" json:"username"`
	Email    string `gorm:"unique;not null;column:EMAIL" json:"email"`
	Password string `gorm:"not null;column:PASSWORD" json:"password"`
	Notes    []Note
}
