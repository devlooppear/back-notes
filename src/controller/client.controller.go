package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"notes-back/src/constants"
	"notes-back/src/helper/logs"
	"notes-back/src/model"
	"notes-back/src/service"

	"github.com/gorilla/mux"
)

func CreateClient(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var client model.Client
	if err := json.NewDecoder(r.Body).Decode(&client); err != nil {
		logs.Warning("Invalid request body: " + err.Error())
		http.Error(w, `{"error":"Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if err := service.CreateClient(&client); err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	logs.Info("Client created successfully")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(client)
}

func GetClientByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		logs.Warning("Invalid ID: " + params["id"])
		http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
		return
	}

	client, err := service.GetClientByID(uint(id))
	if err != nil {
		http.Error(w, `{"error":"Internal server error"}`, http.StatusInternalServerError)
		return
	}
	if client == nil {
		http.Error(w, `{"error":"Client not found"}`, http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(client)
}

func GetAllClients(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	page := constants.DefaultPage
	limit := constants.DefaultLimit

	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	clientsPage, err := service.GetAllClients(page, limit)
	if err != nil {
		logs.Error("Failed to fetch paginated clients: " + err.Error())
		http.Error(w, `{"error":"Failed to fetch clients"}`, http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(clientsPage); err != nil {
		logs.Error("Failed to encode clients response: " + err.Error())
		http.Error(w, `{"error":"Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

func UpdateClient(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, `{"error":"Invalid update data"}`, http.StatusBadRequest)
		return
	}

	if err := service.UpdateClient(uint(id), updates); err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Client updated"})
}

func DeleteClient(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		http.Error(w, `{"error":"Invalid ID"}`, http.StatusBadRequest)
		return
	}

	if err := service.DeleteClient(uint(id)); err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Client deleted"})
}
