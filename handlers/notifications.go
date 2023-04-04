package handlers

import (
	"assignment2/utils"
	"log"
	"net/http"
)

//TODO: clean up documentation

// Handler for registering and viewing webhooks
// Returns a handler function.
// Used for passing down webhookStorage
func NotificationHandler(storage utils.WebhooksStorage) func(http.ResponseWriter, *http.Request) {

	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			viewRegisteredWebhooks(w, r, storage)
		case http.MethodPost:
			registerWebhook(w, r, storage)
		case http.MethodDelete:
			deleteWebhook(w, r, storage)
		default:
			log.Println("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented),
				http.StatusNotImplemented)
		}
	}
}

// Register a webhook only works on post requests.
//
// Request:
// Method: POST
// Path: /energy/v1/notifications/
//
//	{
//	   "url": "https://localhost:8080/client/",
//	   "country": "NOR",
//	   "calls": 5
//	}
//
// Response:
//
//	{
//	    "webhook_id": "OIdksUDwveiwe"
//	}
func registerWebhook(w http.ResponseWriter, r *http.Request,
	storage utils.WebhooksStorage) {

	if !checkWebhookStorage(w, storage) {
		return
	}

	// TODO: REMOVE only for testing purposes
	// storage.Add(utils.Webhook{
	// 	Url:     "test",
	// 	Country: "sweden",
	// 	Calls:   5,
	// })
}

// Delete a webhook with id of webhook
//
// Request:
// Method: DELETE
// Path: /energy/v1/notifications/{id}
//
// Response:
//
//	to be decided
func deleteWebhook(w http.ResponseWriter, r *http.Request,
	storage utils.WebhooksStorage) {

	if !checkWebhookStorage(w, storage) {
		return
	}

}

// Displays registered webhook or webhooks.
// Displays specific webhook if id is given in url path.
// Plural if no id is given in path.
//
// Request
//
//	Method: GET
//	Path: /energy/v1/notifications/{id} or Path: /energy/v1/notifications/
//
// Example response:
//
//	{
//	"webhook_id": "OIdksUDwveiwe",
//	"url": "https://localhost:8080/client/",
//	"country": "NOR",
//	"calls": 5
//	}
//
// Example response for plural:
// [
//
//	{
//	   "webhook_id": "OIdksUDwveiwe",
//	   "url": "https://localhost:8080/client/",
//	   "country": "NOR",
//	   "calls": 5
//	},
//	{
//	   "webhook_id": "DiSoisivucios",
//	   "url": "https://localhost:8081/anotherClient/",
//	   "country": "SWE",
//	   "calls": 2
//	},
//	...
//
// ]
func viewRegisteredWebhooks(w http.ResponseWriter, r *http.Request,
	storage utils.WebhooksStorage) {

	if !checkWebhookStorage(w, storage) {
		return
	}

}

// Checks if webhook storage is available. If it is available return true.
// If not log error and print to user.
func checkWebhookStorage(w http.ResponseWriter, storage utils.WebhooksStorage) bool {
	if storage != nil {
		return true
	}
	// TODO: move message to consts
	log.Println("Webhook storage not available")
	http.Error(w, "Webhook storage not available", http.StatusInternalServerError)
	return false
}
