package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	appnotif "github.com/netel/pruebafb/internal/application/notification"
	"github.com/netel/pruebafb/internal/infrastructure/firebase"
	httpinterface "github.com/netel/pruebafb/internal/interfaces/http"
)

func main() {
	// Load .env file (safe to ignore error in production if env vars are set externally)
	if err := godotenv.Load(); err != nil {
		log.Println("[INFO] .env file not found, using environment variables")
	}

	// Read configuration from environment
	projectID := mustEnv("FIREBASE_PROJECT_ID")
	credsPath := mustEnv("FIREBASE_CREDENTIALS_PATH")
	port := getEnv("PORT", "8080")

	// Read the service-account JSON file
	credsJSON, err := os.ReadFile(credsPath)
	if err != nil {
		log.Fatalf("[FATAL] reading credentials file %q: %v", credsPath, err)
	}

	// ---------- Dependency injection (composition root) ----------

	// Infrastructure: Firebase FCM adapter
	fcmClient, err := firebase.NewFCMClient(projectID, credsJSON)
	if err != nil {
		log.Fatalf("[FATAL] initialising FCM client: %v", err)
	}

	// Application: notification service
	notifService := appnotif.NewService(fcmClient)

	// Interface: HTTP handlers & router
	handler := httpinterface.NewHandler(notifService)
	router := httpinterface.NewRouter(handler)

	// ---------- Start server ----------
	addr := ":" + port
	log.Printf("[INFO] starting pruebafb server on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("[FATAL] server stopped: %v", err)
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("[FATAL] required environment variable %q is not set", key)
	}
	return v
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
