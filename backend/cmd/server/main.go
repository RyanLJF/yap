package main

import (
	"log"
	"net/http"

	"github.com/RyanLJF/yap/backend/internal/router"
)

func main() {
	r := router.New()
	log.Println("Server currently running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
