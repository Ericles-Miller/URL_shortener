package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"github.com/Ericles-Miller/URL_shortener/repository"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

func NewHandler(store repository.IRedis) http.Handler {
	r := chi.NewMux()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	r.Post("/api/shorten", handleShortenedURL(store))
	r.Get("/{code}", handleGetShortenedURL(store))

	return r
}

type PostBody struct {
	URL string `json:"url"`
}

type ApiResponse struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}


func sendJSON(w http.ResponseWriter, resp ApiResponse, status int) {
	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("error ao fazer marshal de json", "error", err)
		sendJSON(w, ApiResponse{Error: "something went wrong"}, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("error ao enviar a resposta", "error", err)
		return
	}
}


