package handlers

import (
	"assignment2/structs"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

//TestHttpGetStatus
//Testing the Status service
func TestHttpGetStatus(t *testing.T) {
	handler := StatusHandler()

	server := httptest.NewServer(http.HandlerFunc(handler))

	defer server.Close()

	client := http.Client{}

	resp, err := client.Get(server.URL + STATUS_ENDPOINT_PATH)

	if err != nil {
		t.Fatal("Get request to URL failed:", err.Error())
	}

	// Decode array
	status := structs.Status{}
	err = json.NewDecoder(resp.Body).Decode(&status)

	if err != nil {
		t.Fatal("Error during decoding:", err.Error())
	}

	//TODO: This validation check must be updated later
	if status.Countries_api != http.StatusOK || strings.Compare(status.Version, "V1") != 0 ||
		status.Notification_db != 0 || status.Webhooks != 0 {
		t.Fatal("Status information is wrong.")
	}
}
