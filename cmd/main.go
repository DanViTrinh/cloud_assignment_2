package main

import (
	"assignment2/constants"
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

	getEndpoint := func(url string) (*http.Response, error) {
		return http.Get(url)
	}

	getTime := func() float64 {
		return handlers.GetTime()
	}
	getVersion := func() string {
		return constants.VERSION_NUMBER
	}

	// Initialises firestore database for webhooks
	firestoreAuthenticationFile := "./" + constants.FIRESTORE_AUTHENTICATION_PATH
	webhooks, err := utils.NewWebhookManager(firestoreAuthenticationFile,
		constants.COLLECTION_NAME)

	// close fire store client
	defer func() {
		err := webhooks.Close()
		if err != nil {
			log.Fatal("Failed to close firebase client", err)
		}
	}()

	// Service shuts down if firestore fails.
	if err != nil {
		log.Println("failed to initialise webhooks," +
			"failed to retrieve: " + firestoreAuthenticationFile)
		log.Fatal(err)
	}

	// Initialises firestore cache
	cache, err := utils.NewCountryCache(firestoreAuthenticationFile, constants.COUNTRY_CACHE)

	// closes cache
	defer func() {
		err := cache.Close()
		if err != nil {
			log.Fatal("failed to close cache")
		}
	}()

	// Service shuts down if firestore fails.
	if err != nil {
		log.Println("failed to initialise cache," +
			"failed to retrieve: " + firestoreAuthenticationFile)
		log.Fatal(err)
	}

	getWebhooks := func() int {
		numberOfWebhooks, err := webhooks.CountWebHooks()
		if err != nil {
			log.Fatal("Error getting webhooks from firebase")
		}
		return numberOfWebhooks
	}

	//The handlers used in this application
	http.HandleFunc(constants.DEFAULT_PATH, handlers.DefaultHandler)
	http.HandleFunc(constants.STATUS_ENDPOINT_PATH+"/", handlers.StatusHandler(
		getEndpoint, getTime, getWebhooks, getVersion, webhooks))
	http.HandleFunc(constants.STATUS_ENDPOINT_PATH, handlers.StatusHandler(
		getEndpoint, getTime, getWebhooks, getVersion, webhooks))
	http.HandleFunc(constants.CURRENT_ENDPOINT_PATH, handlers.CurrentRenewablesHandler(webhooks, cache, getEndpoint))
	http.HandleFunc(constants.CURRENT_ENDPOINT_PATH+"/", handlers.CurrentRenewablesHandler(webhooks, cache, getEndpoint))
	http.HandleFunc(constants.HISTORY_ENDPOINT_PATH, handlers.HistoryRenewablesHandler(webhooks))
	http.HandleFunc(constants.HISTORY_ENDPOINT_PATH+"/", handlers.HistoryRenewablesHandler(webhooks))

	http.HandleFunc(constants.NOTIFICATIONS_ENDPOINT_PATH,
		handlers.NotificationHandler(webhooks))
	http.HandleFunc(constants.NOTIFICATIONS_ENDPOINT_PATH+"/",
		handlers.NotificationHandler(webhooks))

	log.Println("Server starts on port " + port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatalf("failed to initialise server: %v", err)
	}
}
