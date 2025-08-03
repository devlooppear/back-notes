package service

import (
	"errors"
	"notes-back/src/model"

	"gorm.io/gorm"
)

// NoteService manages note operations.
type NoteService struct {
	DB *gorm.DB
}

// CreateNote creates a new note for a given client.
// @Summary Create a new note
// @Description Create a note with title, description and pinned status for a client.
// @Tags Notes
// @Accept json
// @Produce json
// @Param clientID query int true "Client ID"
// @Param title query string true "Note title"
// @Param description query string false "Note description"
// @Param pinned query bool false "Is note pinned"
// @Success 200 {string} string "Created successfully"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /notes [post]
func (s NoteService) CreateNote(clientID uint, title, description string, pinned bool) error {
	note := model.Note{
		Title:       title,
		Description: description,
		Pinned:      pinned,
		ClientID:    clientID,
	}

	return s.DB.Create(&note).Error
}

// GetNoteByID fetches a note by its ID and client ID.
// @Summary Get note by ID and client ID
// @Description Retrieve a specific note belonging to a client.
// @Tags Notes
// @Produce json
// @Param clientID query int true "Client ID"
// @Param noteID query int true "Note ID"
// @Success 200 {object} model.Note
// @Failure 404 {object} map[string]string "Note not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /notes/{noteID} [get]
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

// UpdateNote updates an existing note for a client.
// @Summary Update note
// @Description Update note fields, ensuring ownership by client.
// @Tags Notes
// @Accept json
// @Param clientID query int true "Client ID"
// @Param note body model.Note true "Note object with updates"
// @Success 200 {string} string "Updated successfully"
// @Failure 404 {object} map[string]string "Note not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /notes/{noteID} [patch]
func (s NoteService) UpdateNote(clientID uint, note *model.Note) error {
	var existing model.Note
	err := s.DB.Where("ID = ? AND CLIENT_ID = ?", note.ID, clientID).First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return gorm.ErrRecordNotFound
		}
		return err
	}

	note.ClientID = clientID
	return s.DB.Save(note).Error
}

// DeleteNote deletes a note by note ID and client ID.
// @Summary Delete note
// @Description Delete a specific note of a client.
// @Tags Notes
// @Param clientID query int true "Client ID"
// @Param noteID query int true "Note ID"
// @Success 200 {string} string "Deleted successfully"
// @Failure 404 {object} map[string]string "Note not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /notes/{noteID} [delete]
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

// ListNotesByClient lists all notes belonging to a client.
// @Summary List notes by client
// @Description Get all notes for a given client.
// @Tags Notes
// @Produce json
// @Param clientID query int true "Client ID"
// @Success 200 {array} model.Note
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /clients/{clientID}/notes [get]
func (s NoteService) ListNotesByClient(clientID uint) ([]model.Note, error) {
	var notes []model.Note
	if err := s.DB.Where("CLIENT_ID = ?", clientID).Find(&notes).Error; err != nil {
		return nil, err
	}
	return notes, nil
}
