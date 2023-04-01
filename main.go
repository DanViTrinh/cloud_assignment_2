package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		log.Println("$PORT has not been set. Default is 8080.")
		port = "8080"
	}

	log.Println("Server starts on port " + port)
	http.ListenAndServe(":"+port, nil)
}
