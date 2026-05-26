package main

import (
	"log/slog"
	"net/http"
	"time"
	"github.com/Ericles-Miller/URL_shortener/repository"
	"github.com/Ericles-Miller/URL_shortener/api"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Failed to execute code", "error", err)
	}

	slog.Info("All system offline")
}

func run() error {
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		Password: "",
		DB: 0,
	})

	repository := repository.NewRedis(rdb)
	handler := api.NewHandler(repository)

	s := http.Server{
		ReadTimeout: 5 * 
		time.Second,
		WriteTimeout: 10 * time.Second,
		Addr: ":8080",
		Handler: handler,
		IdleTimeout: time.Minute,
	}

	slog.Info("Server is running")
	if err := s.ListenAndServe(); err != nil {
		return err
	}
	return nil
}

