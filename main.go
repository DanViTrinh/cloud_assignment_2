package main

import (
	"assignment2/handlers"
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
	//The handlers used in this application
	http.HandleFunc(handlers.STATUS_ENDPOINT_PATH, handlers.StatusHandler)

	log.Println("Server starts on port " + port)
	http.ListenAndServe(":"+port, nil)
}
