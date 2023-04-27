package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Test for webhook adding and getting. Also relies on remove to clean up after itself.
func Test_firestoreStorage_Add_And_Get(t *testing.T) {
	collID := GenerateRandomString(10)
	webhooks, err := NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, collID)
	if err != nil {
		t.Fatalf(err.Error())
	}
	defer func(webhooks WebhookManager) {
		err := webhooks.DeleteCollection()
		if err != nil {
			log.Printf("Failed to delete collection %v \n", collID)
		}
	}(webhooks)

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

// Test_countryInvocationEvent tests if a webhook will be triggered and notify the client
// after a certain amount of calls
func Test_countryInvocationEvent(t *testing.T) {
	response := &struct {
		Webhook_id string `json:"webhook_id"`
		Country    string `json:"country"`
		Calls      int    `json:"calls"`
	}{}
	//initializes the client that submits the webhook.
	ClientServer := httptest.NewServer(http.HandlerFunc(mockWebhookClient(response)))
	defer ClientServer.Close()
	//initializes the webhook manager and the server.
	collID := GenerateRandomString(10)
	webhooks, err := NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, collID)
	if err != nil {
		t.Fatalf(err.Error())
	}
	defer func(webhooks WebhookManager) {
		err := webhooks.DeleteCollection()
		if err != nil {
			log.Printf("Failed to delete collection %v \n", collID)
		}
	}(webhooks)

	webhook := structs.StoredWebhook{
		Url:          ClientServer.URL,
		Country:      "ÅÅÅ",
		Calls:        2,
		CurrentCalls: 0,
		Event:        constants.COUNTRY_EVENT,
	}
	_, err = webhooks.Add(webhook)
	if err != nil {
		t.Fatal(err.Error())
	}
	//give the database some time to add the webhook
	//invoke the country and check if a response gets sent
	webhooks.InvokeCountryEvent(webhook.Country)
	if response.Calls != 0 {
		t.Fatalf("Calls should be 0 after one call was %v", response)
	}
	webhooks.InvokeCountryEvent(webhook.Country)
	//Give the request time enough time to arrive
	time.Sleep(2000 * time.Millisecond)
	if response.Webhook_id == "" {
		t.Fatalf("Webhook was not invoked during two seconds %v, fail due to timeout", response)
	}
	if response.Calls != 2 {
		t.Fatalf("Calls should be 2 after two call was %v", response)
	}

}

// Test_endpointInvocationEvent tests if a webhook will be triggered and notify the client
// after a certain amount of calls to an endpoint
func Test_endpointInvocationEvent(t *testing.T) {
	response := &struct {
		Webhook_id string `json:"webhook_id"`
		Url        string `json:"url"`
		Calls      int    `json:"calls"`
	}{}
	//initializes the client that submits the webhook.
	ClientServer := httptest.NewServer(http.HandlerFunc(mockWebhookClient(response)))
	defer ClientServer.Close()
	//initializes the webhook manager and the server.
	collID := GenerateRandomString(10)
	webhooks, err := NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, collID)
	if err != nil {
		t.Fatalf(err.Error())
	}
	defer func(webhooks WebhookManager) {
		err := webhooks.DeleteCollection()
		if err != nil {
			log.Printf("Failed to delete collection %v \n", collID)
		}
	}(webhooks)

	webhook := structs.StoredWebhook{
		Url:          ClientServer.URL,
		Calls:        2,
		CurrentCalls: 0,
		Event:        constants.ENDPOINT_EVENT,
	}
	_, err = webhooks.Add(webhook)
	if err != nil {
		t.Fatal(err.Error())
	}
	//give the database some time to add the webhook
	//invoke the country and check if a response gets sent
	webhooks.InvokeEndpointEvent()
	if response.Calls != 0 {
		t.Fatalf("Calls should be 0 after one call was %v", response)
	}
	webhooks.InvokeEndpointEvent()
	//Give the request time enough time to arrive
	time.Sleep(2000 * time.Millisecond)
	if response.Webhook_id == "" {
		t.Fatalf("Webhook was not invoked during two seconds %v, fail due to timeout", response)
	}
	if response.Calls != 2 {
		t.Fatalf("Calls should be 2 after two call was %v", response)
	}

}

// mockWebhookClient is a function that takes a pointer to a struct and returns a function
// that accepts http posts and decodes them to the struct passed inn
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

// Test_deleteALl_and_getALL tests the deleteALl and getALL functions at the same time
// this is done as the testing of one relies on the other. If this test fails there
// may be records in the test database that need to manually removed.
func Test_deleteALl_and_getALL(t *testing.T) {
	collID := GenerateRandomString(10)
	webhooks, err := NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, collID)
	if err != nil {
		t.Fatalf(err.Error())
	}
	defer func(webhooks WebhookManager) {
		err := webhooks.DeleteCollection()
		if err != nil {
			log.Printf("Failed to delete collection %v \n", collID)
		}
	}(webhooks)

	//purge the collection
	err = webhooks.DeleteCollection()
	if err != nil {
		t.Fatalf(err.Error())
	}
	got, err := webhooks.GetAll(constants.COUNTRY_EVENT)
	if err != nil {
		t.Fatalf(err.Error())
	}
	if len(got) != 0 {
		t.Fatalf("Expected 0 records after database purge was: %v", len(got))
	}
	//define three test webhooks
	testcase := []structs.StoredWebhook{
		{Url: "test1.com", Country: "nor", Calls: 1, CurrentCalls: 0, Event: constants.COUNTRY_EVENT},
		{Url: "test2.com", Country: "nor", Calls: 1, CurrentCalls: 0, Event: constants.COUNTRY_EVENT},
		{Url: "test3.com", Country: "nor", Calls: 1, CurrentCalls: 0, Event: constants.COUNTRY_EVENT},
	}
	//add the testcases
	for _, v := range testcase {
		_, err = webhooks.Add(v)
		if err != nil {
			t.Fatalf(err.Error())
		}
	}
	//get the data from the database
	got, err = webhooks.GetAll(constants.COUNTRY_EVENT)
	if err != nil {
		t.Fatalf(err.Error())
	}
	if len(got) != len(testcase) {
		t.Fatalf("Did not get the same amount of webhooks as registered, was %v, expected %v", len(got), len(testcase))
	}
	sort.Slice(got, func(i, j int) bool { return got[i].Url < got[j].Url })
	for i := range got {
		if got[i].Url != testcase[i].Url || got[i].Country != testcase[i].Country {
			t.Fatalf("error on get all was: %v \n expected:%v", got, testcase)
		}
	}
	time.Sleep(1 * time.Second)
	err = webhooks.DeleteCollection()
	if err != nil {
		t.Fatalf(err.Error())
	}
	got, err = webhooks.GetAll(constants.COUNTRY_EVENT)
	if err != nil {
		t.Fatalf(err.Error())
	}
	if len(got) != 0 {
		t.Fatalf("Failed to delete all records was: %v expected: 0", len(got))
	}
}
