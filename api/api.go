package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func NewHandler(db DbFake) http.Handler {
	r := chi.NewMux()

	r.Post("/api/users", handleCreate(db))
	r.Get("/api/users", handleRetrieveAll(db))
	r.Get("/api/users/{id}", handleRetrieveById(db))
	r.Delete("/api/users/{id}", handleDeleteById(db))
	r.Put("/api/users/{id}", handleUpdateById(db))
	return r
}

func handleUpdateById(db DbFake) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_, ok := db[id]
		if !ok {
			SendJson(w, Response{Error: "ID not found"}, http.StatusNotFound)
			return
		}

		var body User
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJson(w, Response{Error: "invalid body: " + err.Error()}, http.StatusUnprocessableEntity)
			return
		}

		validation := body.Validate()
		if len(validation) > 0 {
			SendJson(w, Response{Error: "validation failed"}, http.StatusBadRequest)
			return
		}

		db[id] = body

		response := UserResponse{
			Id:   id,
			User: body,
		}

		SendJson(w, Response{Data: response}, http.StatusOK)
	}
}

func handleDeleteById(db DbFake) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		result, ok := db[id]
		if !ok {
			SendJson(w, Response{Error: "ID not found"}, http.StatusNotFound)
			return
		}
		delete(db, id)
		SendJson(w, Response{Data: result}, http.StatusOK)
	}
}

func handleRetrieveById(db DbFake) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		result, ok := db[id]
		if !ok {
			SendJson(w, Response{Error: "ID not found"}, http.StatusNotFound)
			return
		}
		SendJson(w, Response{Data: result}, http.StatusOK)
	}
}

func handleRetrieveAll(db DbFake) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		SendJson(w, Response{Data: db}, http.StatusOK)
	}
}

func handleCreate(db DbFake) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body User
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJson(w, Response{Error: "invalid body: " + err.Error()}, http.StatusUnprocessableEntity)
			return
		}

		validation := body.Validate()
		if len(validation) > 0 {
			SendJson(w, Response{Error: "validation failed"}, http.StatusBadRequest)
			return
		}

		id := uuid.New().String()
		db[id] = body

		response := UserResponse{
			Id:   id,
			User: body,
		}

		SendJson(w, Response{Data: response}, http.StatusCreated)
	}
}
