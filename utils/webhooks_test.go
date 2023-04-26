package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"encoding/json"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Test for webhook adding and getting. Also relies on remove to clean up after itself.
func Test_firestoreStorage_Add_And_Get(t *testing.T) {
	webhooks, err := NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)
	if err != nil {
		t.Fatal("Failed to create webhook manager")
	}
	case1 := structs.StoredWebhook{
		Url:          "https://testseetsetset.com",
		Country:      "nor",
		Calls:        0,
		CurrentCalls: 0,
		Event:        constants.COUNTRY_EVENT,
	}
	id, err := webhooks.Add(case1)
	if err != nil {
		t.Fatal(err.Error())
	}
	defer func() {
		err = webhooks.Remove(id)
		if err != nil {
			log.Println("Failed to remove webhook after test")
		}
	}()

	//tries to get the id
	output, err, found := webhooks.Get(constants.COUNTRY_EVENT, id)

	if err != nil {
		t.Fatal(err.Error())
	}

	if found == false {
		t.Fatal("Webhook should have been found")
	}

	if output.Url != case1.Url || output.Country != case1.Country {
		t.Fatalf("Expected: Url: %s country: %s found: url: %s country: %s ", case1.Url, case1.Country, output.Url, output.Country)
	}

}

func Test_fireStoreStorage_get_absent(t *testing.T) {
	webhooks, err := NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)
	if err != nil {
		t.Fatal(err.Error())
	}
	v, err, found := webhooks.Get(constants.ENDPOINT_EVENT, "Should not be here")
	if status.Code(err) != codes.NotFound {
		t.Fatalf("Error code was %v, expected %v", status.Code(err), codes.NotFound)
	}
	if v != (structs.DisplayedWebhook{}) {
		t.Fatalf("Struct should be empty had fields id: %v url: %v country: %v calls: %v ",
			v.WebHookId, v.Url, v.Country, v.Calls)
	}
	if found != false {
		t.Fatalf("Found was true, expected false")
	}
}

//Test_invocations test if a webhook will be triggered and notify the client
//after a certain amount of calls
func Test_invocations(t *testing.T) {
	response := &struct {
		Webhook_id string `json:"webhook_id"`
		Country    string `json:"country"`
		Calls      int    `json:"calls"`
	}{}
	//initializes the client that submits the webhook.
	ClientServer := httptest.NewServer(http.HandlerFunc(mockWebhookClient(response)))
	defer ClientServer.Close()
	//initializes the webhook manager and the server.
	webhooks, err := NewWebhookManager("../"+
		constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)
	if err != nil {
		t.Fatal(err.Error())
	}
	webhook := structs.StoredWebhook{
		Url:          ClientServer.URL,
		Country:      "NOR",
		Calls:        2,
		CurrentCalls: 0,
	}
	id, err := webhooks.Add(webhook)
	if err != nil {
		t.Fatal(err.Error())
	}
	defer func(webhooks WebhookManager, id string) {
		err := webhooks.Remove(id)
		if err != nil {
			log.Println("failed to remove webhook after test")
		}
	}(webhooks, id)
	//todo should maybe use another function than time.sleep
	//give the database some time to add the webhook
	time.Sleep(50 * time.Millisecond)
	//invoke the country and check if a response gets sent
	webhooks.InvokeCountryEvent(webhook.Country)
	if response.Calls != 0 {
		t.Fatalf("Calls should be 0 after one call was %v", response)
	}
	webhooks.InvokeCountryEvent(webhook.Country)
	if response.Calls != 2 {
		t.Fatalf("Calls should be 2 after one call was %v", response)
	}

}

//mockWebhookClient is a function that takes a pointer to a struct and returns a function
//that accepts http posts and decodes them to the struct passed inn
func mockWebhookClient(output interface{}) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			log.Println("error expected post")
			return
		}
		err := json.NewDecoder(r.Body).Decode(output)
		if err != nil {
			log.Println(err.Error())
			return
		}
	}
}
