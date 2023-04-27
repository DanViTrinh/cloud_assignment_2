package handlers

import (
	"assignment2/constants"
	"assignment2/structs"
	"assignment2/utils"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestHttpNotificationsGet
// Testing get single webhook
func Test_HttpNotificationsGet(t *testing.T) {
	// Initialize real webhooks manager
	webhooks, err := utils.NewWebhookManager("../"+
		constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)

	if err != nil {
		t.Fatal("Failed to initialize webhooks", err.Error())
	}

	// Retrieve notification handler with webhooks manager
	handler := NotificationHandler(webhooks)

	// Setup testServer
	testServer := httptest.NewServer(http.HandlerFunc(handler))
	defer testServer.Close()

	// Create client
	client := http.Client{}

	// Test post
	const TEST_URL = "test url"
	const TEST_COUNTRY = "test country"
	const TEST_CALLS = 100000

	// create testWebhook to send to testServer
	testWebhook := structs.StoredWebhook{
		Url:          TEST_URL,
		Country:      TEST_COUNTRY,
		Calls:        TEST_CALLS,
		CurrentCalls: 0,
		Event:        constants.COUNTRY_EVENT,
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

	// Retrieves testServer response from get request
	res, err := client.Get(testServer.URL + constants.NOTIFICATIONS_ENDPOINT_PATH + "/" + webhookId)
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

// todo maybe add more cases here
func Test_registerWebhook(t *testing.T) {
	// Initialize real webhooks manager
	webhooks, err := utils.NewWebhookManager("../"+
		constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)

	if err != nil {
		t.Fatal("Failed to initialize webhooks", err.Error())
	}

	// Retrieve notification handler with webhooks manager
	handler := NotificationHandler(webhooks)

	// Setup testServer
	testServer := httptest.NewServer(http.HandlerFunc(handler))
	defer testServer.Close()

	type arg struct {
		url         string
		contenttype string
		webhook     structs.StoredWebhook
	}
	tests := []struct {
		name string
		args arg
		want structs.DisplayedWebhook
	}{
		{name: "Basic test",
			args: arg{
				url:         testServer.URL + constants.NOTIFICATIONS_ENDPOINT_PATH,
				contenttype: "application/json",
				webhook: structs.StoredWebhook{
					Url:          "something.something",
					Country:      "NOR",
					Calls:        1,
					CurrentCalls: 0,
					Event:        constants.COUNTRY_EVENT,
				},
			},
			want: structs.DisplayedWebhook{
				WebHookId: "",
				Url:       "something.something",
				Country:   "NOR",
				Calls:     1,
			}},
	}
	//runs the test case
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := http.Client{}
			//create a byte array of the webhook
			buff := new(bytes.Buffer)
			err := json.NewEncoder(buff).Encode(tt.args.webhook)
			if err != nil {
				t.Fatal(err.Error())
			}
			//post the webhook to the testServer
			resp, err := client.Post(tt.args.url, tt.args.contenttype, io.NopCloser(buff))
			if err != nil {
				t.Fatal("Post request to URL failed:", err.Error())
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err.Error())
			}
			//read the response body and parse the id string
			output := make(map[string]string)
			err = json.Unmarshal(body, &output)
			if err != nil {
				t.Fatal(err.Error())
			}
			defer func() {
				err := webhooks.Remove(output["webhook_id"])
				if err != nil {
					log.Println(err.Error())
				}
			}()

			//get the webhook that was posted from the database
			webhook, err, _ := webhooks.Get(tt.args.webhook.Event, output["webhook_id"])
			if err != nil {
				t.Fatal(err.Error())
			}
			//assign the generated id to the test object to allow for deep equals check
			tt.want.WebHookId = output["webhook_id"]
			if !reflect.DeepEqual(tt.want, webhook) {
				t.Errorf("Notification webhook post = %v,\n want %v", webhook, tt.want)
			}
		})
	}

}

func Test_HttpNotificationsRemove(t *testing.T) {
	webhooks, err := utils.NewWebhookManager("../"+
		constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)
	if err != nil {
		t.Fatal(err.Error())
	}
	handler := NotificationHandler(webhooks)

	testServer := httptest.NewServer(http.HandlerFunc(handler))
	defer testServer.Close()
	if err != nil {
		t.Fatal("Failed to initialize webhooks", err.Error())
	}
	//adds the webhook
	id, err := webhooks.Add(structs.StoredWebhook{
		Url:          "testtest.test",
		Country:      "nor",
		Calls:        1,
		CurrentCalls: 0,
		Event:        constants.COUNTRY_EVENT,
	})
	if err != nil {
		t.Fatal(err.Error())
	}
	//send the delete request to the testServer for the added webhook
	log.Println(testServer.URL + constants.NOTIFICATIONS_ENDPOINT_PATH + "/" + id)

	request, err := http.NewRequest("DELETE", testServer.URL+constants.NOTIFICATIONS_ENDPOINT_PATH+"/"+id,
		nil)

	if err != nil {
		t.Fatal(err.Error())
	}
	client := http.Client{}
	_, err = client.Do(request)
	if err != nil {
		t.Fatal(err.Error())
	}
	//gets the webhook to check if it is deleted
	_, err, found := webhooks.Get(constants.COUNTRY_EVENT, id)
	if status.Code(err) != codes.NotFound {
		t.Errorf(err.Error())
	}
	if found == true {
		t.Errorf("Found the webhook %v, when it should have been deleted", id)
	}

}
