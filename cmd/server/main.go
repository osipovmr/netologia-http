package main

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"

	"netologia-http/internal/handlers"
	"netologia-http/internal/middleware"
	"netologia-http/internal/storage"
)

func main() {
	store := storage.NewStorage()
	h := handlers.New(store)

	r := mux.NewRouter()
	r.Use(middleware.LogRequest)
	// healthcheck
	r.HandleFunc("/health", h.HealthCheck).Methods(http.MethodGet)
	r.HandleFunc("/tasks", h.GetTasks).Methods(http.MethodGet)
	r.HandleFunc("/tasks", h.CreateTask).Methods(http.MethodPost)

	r.HandleFunc("/tasks/{id}", h.GetTask).Methods(http.MethodGet)
	r.HandleFunc("/tasks/{id}", h.UpdateTask).Methods(http.MethodPut)
	r.HandleFunc("/tasks/{id}", h.DeleteTask).Methods(http.MethodDelete)

	slog.Info("server listening on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		slog.Error(err.Error())
	}
}
