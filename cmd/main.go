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
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/vote_db?sslmode=disable"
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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Starting vote-service API on port %s...\n", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
