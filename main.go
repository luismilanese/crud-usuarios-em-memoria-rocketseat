package main

import (
	"crudmemoria/api"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	slog.Info("program started")
	if err := run(); err != nil {
		slog.Error("failed to run", "error", err)
		os.Exit(1)
	}
	slog.Info("program ended")
}

func run() error {
	db := make(api.DbFake)

	handler := api.NewHandler(db)
	s := http.Server{
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  time.Minute,
		WriteTimeout: 10 * time.Second,
		Addr:         ":8080",
		Handler:      handler,
	}

	if err := s.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
