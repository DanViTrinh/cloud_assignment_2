package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"testing"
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
	output, err, found := webhooks.Get(id)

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
	v, err, found := webhooks.Get("Should not be here")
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
