package main

import (
	"log"
	"os"

	"biodata-ocr/backend/config"
	"biodata-ocr/backend/migrations"
	"biodata-ocr/backend/routes"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file (ignore error if not found — Docker uses env vars directly)
	_ = godotenv.Overload()

	// Connect to database
	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	migrations.Migrate(db)

	// Setup router
	r := routes.SetupRouter(db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Backend server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
