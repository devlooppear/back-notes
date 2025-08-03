package model

type Note struct {
	Base
	Title       string
	Description string
	Pinned      bool
	ClientID    uint
}
