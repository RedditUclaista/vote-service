package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/RedditUclaista/vote-service/internal/database"
	handler "github.com/RedditUclaista/vote-service/internal/delivery/http"
	"github.com/RedditUclaista/vote-service/internal/usecases"
)

func main() {
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" { dbHost = "localhost" }
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" { dbPort = "5432" }
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" { dbUser = "postgres" }
	dbPass := os.Getenv("DB_PASSWORD")
	if dbPass == "" { dbPass = "postgres" }
	dbName := os.Getenv("DB_NAME")
	if dbName == "" { dbName = "vote_db" }

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://" + dbUser + ":" + dbPass + "@" + dbHost + ":" + dbPort + "/" + dbName + "?sslmode=disable"
	}

	ctx := context.Background()

	// Initialize pgxpool
	dbPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Fatalf("Database not responding: %v\n", err)
	}

	// Initialize Echo
	e := echo.New()

	// Initialize dependencies
	repo := database.NewVoteRepository(dbPool)
	useCase := usecases.NewVoteUseCase(repo)
	handler.NewVoteHandler(e, useCase)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = os.Getenv("PORT")
	}
	if port == "" {
		port = "10008"
	}
	
	log.Printf("Starting vote-service API on port %s...\n", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
