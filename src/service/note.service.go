package service

import (
	"errors"
	"notes-back/src/model"

	"gorm.io/gorm"
)

type NoteService struct {
	DB *gorm.DB
}

func (s NoteService) CreateNote(clientID uint, title, description string, pinned bool) error {
	note := model.Note{
		Title:       title,
		Description: description,
		Pinned:      pinned,
		ClientID:    clientID,
	}

	return s.DB.Create(&note).Error
}

func (s NoteService) GetNoteByID(id uint) (*model.Note, error) {
	var note model.Note
	if err := s.DB.First(&note, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &note, nil
}

func (s NoteService) UpdateNote(note *model.Note) error {
	return s.DB.Save(note).Error
}

func (s NoteService) DeleteNote(id uint) error {
	return s.DB.Delete(&model.Note{}, id).Error
}

func (s NoteService) ListNotesByClient(clientID uint) ([]model.Note, error) {
	var notes []model.Note
	if err := s.DB.Where("CLIENT_ID = ?", clientID).Find(&notes).Error; err != nil {
		return nil, err
	}
	return notes, nil
}
