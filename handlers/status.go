package handlers

import (
	"assignment2/structs"
	"encoding/json"
	"log"
	"net/http"
)

// StatusHandler
//Handles different methods in status path. Only functionality for get
//is implemented.
func StatusHandler() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			statusHandlerGet(w, r)
		default:
			log.Println("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
			return
		}
	}
}

//statusHandlerGet
//Contains the functionality for status endpoint
func statusHandlerGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")

	var statusObj structs.Status

	//Getting the response from countries API
	respRestCountries, err := http.Get(REST_COUNTRIES_PATH)

	if err != nil {
		log.Println("Error when getting the response from REST countries API.")
		statusObj.Countries_api = http.StatusServiceUnavailable
	} else {
		statusObj.Countries_api = respRestCountries.StatusCode
	}

	version := "V1"
	statusObj.Version = version

	//Gets the time since last service restart
	upTime := GetTime()
	statusObj.Uptime = upTime

	err = json.NewEncoder(w).Encode(statusObj)
	if err != nil {
		if err != nil {
			log.Println("Error during encoding: " + err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}
