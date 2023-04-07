package handlers

import (
	"assignment2/structs"
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func getTestCases() (structs.Status, structs.Status) {
	//Test case 1
	countriesApiStatusCode := http.StatusOK
	notificationDbStatusCode := http.StatusOK
	numberOfWebhooks := 5
	versionNumber := "V1"
	upTime := 30.0
	case1 := structs.Status{countriesApiStatusCode,
		notificationDbStatusCode, numberOfWebhooks,
		versionNumber, upTime}

	//Test case 2
	countriesApiStatusCode = http.StatusServiceUnavailable
	notificationDbStatusCode = http.StatusBadRequest
	numberOfWebhooks = 100
	versionNumber = "V2.1"
	upTime = 46.32
	case2 := structs.Status{countriesApiStatusCode,
		notificationDbStatusCode, numberOfWebhooks,
		versionNumber, upTime}

	return case1, case2
}

func case1() func(url string) (*http.Response, error) {
	//Test case 1
	countriesApiStatusCode := http.StatusOK
	notificationDbStatusCode := http.StatusOK
	numberOfWebhooks := 5
	versionNumber := "V1"
	upTime := 30.0
	case1 := structs.Status{countriesApiStatusCode,
		notificationDbStatusCode, numberOfWebhooks,
		versionNumber, upTime}
	caseAsByte, err := json.Marshal(case1)
	if err != nil {

	}
	body := bytes.NewBuffer(caseAsByte)
	return func(url string) (*http.Response, error) {
		return &http.Response{
			StatusCode: 200,
			Body:       ioutil.NopCloser(body),
		}, nil
	}
}

//TestHttpGetStatus
//Testing the Status service
func TestHttpGetStatus(t *testing.T) {
	// Define a mock implementation of http.Get() that returns test data
	mockHTTPGet := case1()

	// Call GetUserNames() with the mock http.Get() implementation
	server := httptest.NewServer(http.HandlerFunc(StatusHandler(mockHTTPGet)))

	defer server.Close()

	client := http.Client{}

	resp, err := client.Get(server.URL)

	if err != nil {
		t.Fatal("Get request to URL failed:", err.Error())
	}

	// Decode array
	status := structs.Status{}
	err = json.NewDecoder(resp.Body).Decode(&status)

	if err != nil {
		t.Fatal("Error during decoding:", err.Error())
	}

	if status.Countries_api != http.StatusOK || strings.Compare(status.Version, "V1") != 0 ||
		status.Notification_db != http.StatusOK || status.Webhooks != 5 || status.Uptime != 30.0 {
		t.Fatal("Status information is wrong.")
	}
}
