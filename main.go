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

	getStatusEndpoint := func(url string) (*http.Response, error) {
		return http.Get(url)
	}

	getTime := func() float64 {
		return handlers.GetTime()
	}
	getWebhooks := func() int {
		//TODO: function is not implemented yet so a hardcoded value is returned
		//return handlers.GetWebhooks()
		return 5
	}
	getVersion := func() string {
		return handlers.VERSION_NUMBER
	}

	//The handlers used in this application
	http.HandleFunc(handlers.STATUS_ENDPOINT_PATH, handlers.StatusHandler(
		getStatusEndpoint, getTime, getWebhooks, getVersion))
	http.HandleFunc(handlers.CURRENT_ENDPOINT_PATH, handlers.CurrentRenewablesHandler)
	http.HandleFunc(handlers.HISTORY_ENDPOINT_PATH, handlers.HistoryRenewablesHandler)

	// Initialises firestore database for webhooks
	webhookStorage, err := utils.NewWebhooksStorage()

	// Service shuts down if firestore fails.
	if err != nil {
		log.Fatal(err)
	}

	// close fire store client
	defer func() {
		err := webhookStorage.Close()
		if err != nil {
			log.Fatal("Failed to close firebase client", err)
		}
	}()

	http.HandleFunc(handlers.NOTIFICATIONS_ENDPOINT_PATH,
		handlers.NotificationHandler(webhookStorage))
	http.HandleFunc(handlers.NOTIFICATIONS_ENDPOINT_PATH+"/",
		handlers.NotificationHandler(webhookStorage))

	log.Println("Server starts on port " + port)
	http.ListenAndServe(":"+port, nil)
}
