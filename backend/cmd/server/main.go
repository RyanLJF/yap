package main

import (
	"log"
	"net/http"
	"os"

	"github.com/RyanLJF/yap/backend/internal/database"
	"github.com/RyanLJF/yap/backend/internal/router"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	pool, err := database.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("Could not connect to database: ", err)
	}
	defer pool.Close()
	log.Println("Successfully connected to database")

	r := router.New()
	log.Println("Server currently running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
