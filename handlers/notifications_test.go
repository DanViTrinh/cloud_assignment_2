package handlers

import (
	"assignment2/constants"
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHttpNotificationsGet
// Testing get single webhook 
func TestHttpNotificationsGet(t *testing.T) {
	// Initialise real webhooks manager
	webhooks, err := utils.NewWebhookManager("../" + constants.FIRESTORE_AUTHENTICATION_PATH)

	if err != nil {
		t.Fatal("Failed to initialise webhooks", err.Error())
	}

	// Retrieve notification handler with webhooks manager
	handler := NotificationHandler(webhooks)

	// Setup server
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Create client
	client := http.Client{}

	// Test post
	const TEST_URL = "test url"
	const TEST_COUNTRY = "test country"
	const TEST_CALLS = 100000

	// create testWebhook to send to server
	testWebhook := structs.StoredWebhook{
		Url:          TEST_URL,
		Country:      TEST_COUNTRY,
		Calls:        TEST_CALLS,
		CurrentCalls: 0,
	}

	// Add test webhook
	webhookId, err := webhooks.Add(testWebhook)
	if err != nil {
		t.Fatal("Failed to add webhook for testing", err.Error())
	}

	// Retrieves server response from get request
	res, err := client.Get(server.URL + NOTIFICATIONS_ENDPOINT_PATH + "/" + webhookId)
	if err != nil {
		t.Fatal("Get request to URL failed:", err.Error())
	}

	// Decode response
	foundWebhook := structs.DisplayedWebhook{}
	err2 := json.NewDecoder(res.Body).Decode(&foundWebhook)
	if err2 != nil {
		t.Fatal("Error during decoding of response:", err2.Error())
	}

	// check if the return webhook is valid
	if foundWebhook.WebHookId != webhookId {
		t.Errorf("Mismatched webhook returned, want: %v, got: %v",
			webhookId, foundWebhook.WebHookId)
	}

	if foundWebhook.Calls != testWebhook.Calls {
		t.Errorf("Mismatched webhook returned, want: %v, got: %v",
			testWebhook.Calls, foundWebhook.Calls)
	}

	if foundWebhook.Url != testWebhook.Url {
		t.Errorf("Mismatched webhook returned, want: %v, got: %v",
			testWebhook.Url, foundWebhook.Url)
	}

	if foundWebhook.Country != testWebhook.Country {
		t.Errorf("Mismatched webhook returned, want: %v, got: %v",
			testWebhook.Country, foundWebhook.Country)
	}
}
