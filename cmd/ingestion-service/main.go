package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/roberthafner/codesage/internal/api"
)

func main() {
	initLogger()

	http.HandleFunc("/health", api.HandleHealth)
	http.HandleFunc("/webhooks/jira", api.HandleJiraWebhook)

	slog.Info("Server listening on :8081...")
	http.ListenAndServe(":8081", nil)
}

func initLogger() {
	// Initialize a JSON handler (Best for Production/Docker)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// Set as global (optional)
	slog.SetDefault(logger)
}
