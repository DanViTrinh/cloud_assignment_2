package main

import (
	"assignment2/handlers"
	"assignment2/utils"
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

	// Initialises firestore database for webhooks
	webhookStorage, err := utils.NewWebhooksStorage()

	// Error is logged, but not printed to the user here
	// error is printed to the user when the user tries to reach firestore
	if err != nil {
		log.Println(err)
	}

	http.HandleFunc(handlers.NOTIFICATIONS_ENDPOINT_PATH,
		handlers.NotificationHandler(webhookStorage))
	http.HandleFunc(handlers.NOTIFICATIONS_ENDPOINT_PATH+"/",
		handlers.NotificationHandler(webhookStorage))

	log.Println("Server starts on port " + port)
	http.ListenAndServe(":"+port, nil)
}
