package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"github.com/Ericles-Miller/URL_shortener/repository"
	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
)

type getShortenedURLResponse struct {
	FullURL string `json:"full_url"`
}

type shortenedURLRequest struct {
	URL string `json:"url"`
}

type shortenedURLResponse struct {
	Code string `json:"code"`
}


func handleShortenedURL(repository repository.IRedis) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body shortenedURLRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJSON(w, ApiResponse{Error: "invalid request body"}, http.StatusUnprocessableEntity)
			return
		}

		if _, err := url.ParseRequestURI(body.URL); err != nil {
			sendJSON(w, ApiResponse{Error: "invalid url"}, http.StatusBadRequest)
			return
		}

		code, err := repository.SaveShortenedURL(r.Context(), body.URL)
		
		if err != nil {
			slog.Error("failed to create shortened url", "error", err)
			sendJSON(w, ApiResponse{Error: "internal server error"}, http.StatusInternalServerError)
			return
		}

		sendJSON(w, ApiResponse{Data: shortenedURLResponse{Code: code}}, http.StatusCreated)
	}
}

func handleGetShortenedURL(repository repository.IRedis) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := chi.URLParam(r, "code")
		
		fullURL, err := repository.GetFullURL(r.Context(), code)
		if err != nil {
			if errors.Is(err, redis.Nil) {
				sendJSON(w, ApiResponse{Error: "url not found"}, http.StatusNotFound)
				return
			}
			slog.Error("failed to get full url", "error", err)
			sendJSON(w, ApiResponse{Error: "internal server error"}, http.StatusInternalServerError)
			return
		}

		sendJSON(w, ApiResponse{Data: getShortenedURLResponse{FullURL: fullURL}}, http.StatusOK)
	}
}