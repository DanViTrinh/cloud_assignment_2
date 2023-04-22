package handlers

import (
	"assignment2/constants"
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHttpNotificationsGet
// Testing get single webhook
func TestHttpNotificationsGet(t *testing.T) {
	// Initialize real webhooks manager
	webhooks, err := utils.NewWebhookManager("../"+
		constants.FIRESTORE_AUTHENTICATION_PATH, constants.COLLECTION_NAME)

	if err != nil {
		t.Fatal("Failed to initialize webhooks", err.Error())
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

	// Remove the test webhook
	defer func() {
		err := webhooks.Remove(webhookId)
		if err != nil {
			t.Fatal("Failed to remove test webhook")
		}
	}()

	// Retrieves server response from get request
	res, err := client.Get(server.URL + NOTIFICATIONS_ENDPOINT_PATH + "/" + webhookId)
	if err != nil {
		t.Fatal("Get request to URL failed:", err.Error())
	}

	// Decode response
	foundWebhooks := []structs.DisplayedWebhook{}
	err2 := json.NewDecoder(res.Body).Decode(&foundWebhooks)
	if err2 != nil {
		t.Fatal("Error during decoding of response:", err2.Error())
	}

	// check if the return webhook is valid
	// check if the length is correct
	if len(foundWebhooks) != 1 {
		log.Fatal("Incorrect amount of webhooks returned")
	}

	if foundWebhooks[0].WebHookId != webhookId {
		t.Errorf("Mismatched webhook returned, want: %v, got: %v",
			webhookId, foundWebhooks[0].WebHookId)
	}

	if foundWebhooks[0].Calls != testWebhook.Calls {
		t.Errorf("Mismatched webhook returned, want: %v, got: %v",
			testWebhook.Calls, foundWebhooks[0].Calls)
	}

	if foundWebhooks[0].Url != testWebhook.Url {
		t.Errorf("Mismatched webhook returned, want: %v, got: %v",
			testWebhook.Url, foundWebhooks[0].Url)
	}

	if foundWebhooks[0].Country != testWebhook.Country {
		t.Errorf("Mismatched webhook returned, want: %v, got: %v",
			testWebhook.Country, foundWebhooks[0].Country)
	}
}
