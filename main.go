package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"

	"game-vault/db"
	"game-vault/handlers"
)

func main() {
	// Load .env file from project root
	wd, _ := os.Getwd()
	envPath := filepath.Join(wd, ".env")
	godotenv.Load(envPath)

	db.Init()

	mux := http.NewServeMux()

	// RAWG proxy
	mux.HandleFunc("GET /api/search", handlers.SearchGames)
	mux.HandleFunc("GET /api/games/{rawg_id}", handlers.GetGameDetail)

	// Library CRUD
	mux.HandleFunc("GET /api/library/stats", handlers.GetStats)
	mux.HandleFunc("GET /api/library", handlers.GetLibrary)
	mux.HandleFunc("POST /api/library", handlers.AddGame)
	mux.HandleFunc("PUT /api/library/{id}", handlers.UpdateGame)
	mux.HandleFunc("DELETE /api/library/{id}", handlers.DeleteGame)

	log.Println("server corriendo en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
