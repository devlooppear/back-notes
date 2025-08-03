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

func (s NoteService) GetNoteByID(clientID, noteID uint) (*model.Note, error) {
	var note model.Note
	err := s.DB.Where("ID = ? AND CLIENT_ID = ?", noteID, clientID).First(&note).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &note, nil
}

func (s NoteService) UpdateNote(clientID uint, note *model.Note) error {
	var existing model.Note
	err := s.DB.Where("ID = ? AND CLIENT_ID = ?", note.ID, clientID).First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return gorm.ErrRecordNotFound
		}
		return err
	}

	// Prevent changing ownership by resetting ClientID
	note.ClientID = clientID

	return s.DB.Save(note).Error
}

func (s NoteService) DeleteNote(clientID, noteID uint) error {
	result := s.DB.Where("ID = ? AND CLIENT_ID = ?", noteID, clientID).Delete(&model.Note{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s NoteService) ListNotesByClient(clientID uint) ([]model.Note, error) {
	var notes []model.Note
	if err := s.DB.Where("CLIENT_ID = ?", clientID).Find(&notes).Error; err != nil {
		return nil, err
	}
	return notes, nil
}
