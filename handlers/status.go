package handlers

import (
	"assignment2/structs"
	"encoding/json"
	"log"
	"net/http"
)

//Different types used by StatusHandler
type HttpGetFunc func(url string) (*http.Response, error)
type GetTimeFunc func() float64
type GetWebHooksFunc func() int
type GetVersionFunc func() string

// StatusHandler
//Handles different methods in status path. Only functionality for get
//is implemented.
func StatusHandler(httpGet HttpGetFunc, getTime GetTimeFunc,
	getWebhooks GetWebHooksFunc, getVersion GetVersionFunc) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			statusHandlerGet(httpGet, getTime, getWebhooks, getVersion, w)
		default:
			log.Println("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
			return
		}
	}
}

//statusHandlerGet
//Contains the functionality for status endpoint
func statusHandlerGet(httpGet HttpGetFunc, getTime GetTimeFunc,
	getWebhooks GetWebHooksFunc, getVersion GetVersionFunc, w http.ResponseWriter) {
	w.Header().Set("content-type", "application/json")

	var statusObj structs.Status

	respRestCountries, err := httpGet(REST_COUNTRIES_PATH)
	if err != nil {
		log.Println("Error when getting the response from REST countries API.")
		statusObj.Countries_api = http.StatusServiceUnavailable
	} else {
		statusObj.Countries_api = respRestCountries.StatusCode
	}

	respFireStore, err := httpGet("PATH_TO_FIRESTORE")
	if err != nil {
		log.Println("Error when getting the response from firestore.")
		statusObj.Notification_db = http.StatusServiceUnavailable
	} else {
		statusObj.Notification_db = respFireStore.StatusCode
	}

	version := getVersion()
	statusObj.Version = version

	//Gets the time since last service restart
	upTime := getTime()
	statusObj.Uptime = upTime

	webhooks := getWebhooks()
	statusObj.Webhooks = webhooks

	err = json.NewEncoder(w).Encode(statusObj)
	if err != nil {
		if err != nil {
			log.Println("Error during encoding: " + err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}
