package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"notes-back/src/config/database"
	"notes-back/src/controller"
)

func RegisterRoutes() http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message":"API is running"}`))
	}).Methods("GET")

	api := r.PathPrefix("/api").Subrouter()

	api.HandleFunc("/clients", controller.CreateClient).Methods("POST")
	api.HandleFunc("/clients", controller.GetAllClients).Methods("GET")
	api.HandleFunc("/clients/{id}", controller.GetClientByID).Methods("GET")
	api.HandleFunc("/clients/{id}", controller.UpdateClient).Methods("PATCH")
	api.HandleFunc("/clients/{id}", controller.DeleteClient).Methods("DELETE")

	noteController := controller.NewNoteController(database.DB)

	api.HandleFunc("/clients/{clientId}/notes", noteController.ListNotesHandler).Methods("GET")
	api.HandleFunc("/clients/{clientId}/notes", noteController.CreateNoteHandler).Methods("POST")
	api.HandleFunc("/clients/{clientId}/notes/{noteId}", noteController.GetNoteHandler).Methods("GET")
	api.HandleFunc("/clients/{clientId}/notes/{noteId}", noteController.UpdateNoteHandler).Methods("PUT")
	api.HandleFunc("/clients/{clientId}/notes/{noteId}", noteController.DeleteNoteHandler).Methods("DELETE")

	return r
}
