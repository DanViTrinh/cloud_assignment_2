package main

import (
	"assignment2/handlers"
	"log"
	"net/http"
	"os"
)

func main() {
	//Sets start time
	handlers.SetTime()

	port := os.Getenv("PORT")
	if port == "" {
		log.Println("$PORT has not been set. Default is 8080.")
		port = "8080"
	}
	//The handlers used in this application
	http.HandleFunc(handlers.STATUS_ENDPOINT_PATH, handlers.StatusHandler())
	http.HandleFunc(handlers.CURRENT_ENDPOINT_PATH, handlers.CurrentRenewablesHandler)
	http.HandleFunc(handlers.HISTORY_ENDPOINT_PATH, handlers.HistoryRenewablesHandler)

	http.HandleFunc(handlers.NOTIFICATIONS_ENDPOINT_PATH, handlers.NotificationHandler(nil))
	http.HandleFunc(handlers.NOTIFICATIONS_ENDPOINT_PATH+"/", handlers.NotificationHandler(nil))

	log.Println("Server starts on port " + port)
	http.ListenAndServe(":"+port, nil)
}
