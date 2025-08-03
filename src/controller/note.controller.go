package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"notes-back/src/model"
	"notes-back/src/service"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type NoteController struct {
	noteService *service.NoteService
}

func NewNoteController(db *gorm.DB) *NoteController {
	return &NoteController{
		noteService: &service.NoteService{DB: db},
	}
}

func (c *NoteController) CreateNoteHandler(w http.ResponseWriter, r *http.Request) {
	clientID, err := strconv.ParseUint(mux.Vars(r)["clientId"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	var payload struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Pinned      bool   `json:"pinned"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = c.noteService.CreateNote(uint(clientID), payload.Title, payload.Description, payload.Pinned)
	if err != nil {
		http.Error(w, "Failed to create note: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (c *NoteController) GetNoteHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	clientID, err1 := strconv.ParseUint(vars["clientId"], 10, 64)
	noteID, err2 := strconv.ParseUint(vars["noteId"], 10, 64)

	if err1 != nil || err2 != nil {
		http.Error(w, "Invalid client ID or note ID", http.StatusBadRequest)
		return
	}

	note, err := c.noteService.GetNoteByID(uint(clientID), uint(noteID))
	if err != nil {
		http.Error(w, "Error fetching note: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if note == nil {
		http.Error(w, "Note not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(note)
}

func (c *NoteController) UpdateNoteHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	clientID, err1 := strconv.ParseUint(vars["clientId"], 10, 64)
	noteID, err2 := strconv.ParseUint(vars["noteId"], 10, 64)

	if err1 != nil || err2 != nil {
		http.Error(w, "Invalid client ID or note ID", http.StatusBadRequest)
		return
	}

	var note model.Note
	if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	note.ID = uint(noteID)
	note.ClientID = uint(clientID)

	err := c.noteService.UpdateNote(uint(clientID), &note)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Note not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to update note: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c *NoteController) DeleteNoteHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	clientID, err1 := strconv.ParseUint(vars["clientId"], 10, 64)
	noteID, err2 := strconv.ParseUint(vars["noteId"], 10, 64)

	if err1 != nil || err2 != nil {
		http.Error(w, "Invalid client ID or note ID", http.StatusBadRequest)
		return
	}

	err := c.noteService.DeleteNote(uint(clientID), uint(noteID))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Note not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to delete note: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c *NoteController) ListNotesHandler(w http.ResponseWriter, r *http.Request) {
	clientID, err := strconv.ParseUint(mux.Vars(r)["clientId"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	notes, err := c.noteService.ListNotesByClient(uint(clientID))
	if err != nil {
		http.Error(w, "Failed to fetch notes: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(notes)
}
