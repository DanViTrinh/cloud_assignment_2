package handlers

import (
	"assignment2/structs"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
)

type HttpGetFunc func(url string) (*http.Response, error)

// StatusHandler
//Handles different methods in status path. Only functionality for get
//is implemented.
func StatusHandler(httpGet HttpGetFunc) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			statusHandlerGet(httpGet, w)
		default:
			log.Println("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
			return
		}
	}
}

//statusHandlerGet
//Contains the functionality for status endpoint
func statusHandlerGet(httpGet HttpGetFunc, w http.ResponseWriter) {
	w.Header().Set("content-type", "application/json")

	var statusObj structs.Status

	respRestCountries, err := httpGet(REST_COUNTRIES_PATH)
	if err != nil {
		log.Println("Error when getting the response from REST countries API.")
		statusObj.Countries_api = http.StatusServiceUnavailable
	}
	body, err := ioutil.ReadAll(respRestCountries.Body)
	if err != nil {

	}
	err = json.Unmarshal(body, &statusObj)
	if err != nil {

	}
	//Actual service called
	if strings.Compare(statusObj.Version, "") == 0 {
		//Getting the response from countries API

		fmt.Println(statusObj.Version)

		statusObj.Countries_api = respRestCountries.StatusCode

		respFireStore, err := httpGet("PATH_TO_FIRESTORE")

		if err != nil {
			log.Println("Error when getting the response from REST countries API.")
			statusObj.Notification_db = http.StatusServiceUnavailable
		} else {
			statusObj.Notification_db = respFireStore.StatusCode
		}

		version := "V1"
		statusObj.Version = version

		//Gets the time since last service restart
		upTime := GetTime()
		statusObj.Uptime = upTime

	} else {
		//testing

		//Getting the response from countries API
		respRestCountries, err = httpGet(REST_COUNTRIES_PATH)

		if err != nil {
			log.Fatal("Error during testing when unmarshalling")
			return
		}
	}

	err = json.NewEncoder(w).Encode(statusObj)
	if err != nil {
		if err != nil {
			log.Println("Error during encoding: " + err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}
