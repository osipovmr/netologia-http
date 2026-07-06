package handlers

import (
	"encoding/json"
	"net/http"
	"netologia-http/internal/models"
	"netologia-http/internal/storage"

	"github.com/gorilla/mux"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

func writeJSONError(w http.ResponseWriter, status int, msg string, details string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorResponse{
		Error:   msg,
		Details: details,
	})
}

type Handler struct{ store storage.Storage }

func New(s storage.Storage) *Handler { return &Handler{store: s} }

func (h *Handler) GetTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.store.List()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(tasks)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "task not found", "")
		return
	}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var task models.TaskCreate
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid body", "")
		return
	}

	created, err := h.store.Create(task)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad request", "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	errJson := json.NewEncoder(w).Encode(created)
	if errJson != nil {
		writeJSONError(w, http.StatusInternalServerError, "error", "")
	}
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	var task models.TaskUpdate
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid body", "")
		return
	}

	updated, err := h.store.Update(id, task)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "task not found", "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	errJson := json.NewEncoder(w).Encode(updated)
	if errJson != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	if err := h.store.Delete(id); err != nil {
		writeJSONError(w, http.StatusNotFound, "task not found", "")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	task, found := h.store.Get(id)
	if !found {
		writeJSONError(w, http.StatusNotFound, "task not found", "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	errJson := json.NewEncoder(w).Encode(task)
	if errJson != nil {
		writeJSONError(w, http.StatusInternalServerError, "error", "")
	}
}

func parseID(w http.ResponseWriter, r *http.Request) (string, bool) {
	vars := mux.Vars(r)
	idStr, ok := vars["id"]
	if !ok || idStr == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		writeJSONError(w, http.StatusBadRequest, "id is required", "")
		return "", false
	}
	return idStr, true
}
