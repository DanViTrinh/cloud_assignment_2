package handlers

import (
	"assignment2/constants"
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"log"
	"net/http"
)

// Different types used by StatusHandler

type HttpGetFunc func(url string) (*http.Response, error)
type GetTimeFunc func() float64
type GetWebHooksFunc func() int
type GetVersionFunc func() string

// StatusHandler
// Handles different methods in status path. Only functionality for get
// is implemented.
func StatusHandler(httpGet HttpGetFunc, getTime GetTimeFunc,
	getWebhooks GetWebHooksFunc, getVersion GetVersionFunc, webhook utils.WebhookManager) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			webhook.InvokeEndpointEvent()
			statusHandlerGet(httpGet, getTime, getWebhooks, getVersion, webhook, w)
		default:
			log.Println("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
			return
		}
	}
}

// statusHandlerGet
// Contains the functionality for status endpoint
func statusHandlerGet(httpGet HttpGetFunc, getTime GetTimeFunc,
	getWebhooks GetWebHooksFunc, getVersion GetVersionFunc, webhook utils.WebhookManager, w http.ResponseWriter) {
	w.Header().Set("content-type", "application/json")

	var statusObj structs.Status

	respRestCountries, err := httpGet(constants.REST_COUNTRIES_PATH)
	if err != nil {
		log.Println("Error when getting the response from REST countries API.")
		statusObj.Countries_api = http.StatusServiceUnavailable
	} else {
		statusObj.Countries_api = respRestCountries.StatusCode
	}

	fireStoreStatus := utils.WebhookManager.Status(webhook)

	if fireStoreStatus != 0 {
		statusObj.Notification_db = fireStoreStatus
	} else {
		statusObj.Notification_db = http.StatusOK
	}

	version := getVersion()
	statusObj.Version = version

	//Gets the time since last service restart
	upTime := getTime()
	statusObj.Uptime = upTime

	numberOfWebhooks := getWebhooks()
	statusObj.Webhooks = numberOfWebhooks

	err = json.NewEncoder(w).Encode(statusObj)
	if err != nil {
		if err != nil {
			log.Println("Error during encoding: " + err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}
