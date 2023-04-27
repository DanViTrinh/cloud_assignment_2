package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TODO: move consts out
// const collectionName = "webhooks"

// Unified way of accessing webhooks
type WebhookManager interface {
	Add(webhook structs.StoredWebhook) (string, error)
	Get(eventType, id string) (structs.DisplayedWebhook, error, bool)
	GetAll(eventType string) ([]structs.DisplayedWebhook, error)
	DeleteCollection() error
	Close() error
	Remove(id string) error
	InvokeCountryEvent(country string)
	InvokeEndpointEvent()
	Status() int
	CountWebHooks() (int, error)
}

// Represents a firestore storage connection
type firestoreWebhooks struct {
	fireStoreClient *firestore.Client
	ctx             context.Context
	collectionName  string
}

// Add a webhook to firestoreStorage, returns the id if successful.
// Empty string and error if the operation was not successful.
func (webhooks *firestoreWebhooks) Add(webhook structs.StoredWebhook) (string, error) {
	// omits the write time
	id, _, err := webhooks.fireStoreClient.Collection(webhooks.collectionName).
		Add(webhooks.ctx, webhook)
	if err != nil {
		return "", err
	}
	return id.ID, nil
}

// Get one DisplayedWebhook struct
//
// Parameters:
//
// id - id of webhook, id was displayed when the webhook was created.
//
// Returns:
//
//	structs.DisplayedWebhook - a webhook struct that is human readable.
//	error - if an error occurred while getting the webhook
//	bool - 	false if the operation went through, but the webhook was not found.
//			otherwise true is returned.
//
// Example use:
//
//	webhook, err, ok := webhooks.Get(id)
//	if err != nil {
//		if !ok {
//			handle no webhooks found
//		}
//		handle general error
//	}
//	display webhook
func (webhooks *firestoreWebhooks) Get(eventType, id string) (structs.DisplayedWebhook, error, bool) {

	res := webhooks.fireStoreClient.Collection(webhooks.collectionName).Doc(id)

	doc, err := res.Get(webhooks.ctx)

	if err != nil {
		if status.Code(err) == codes.NotFound {
			return structs.DisplayedWebhook{}, err, false
		}
		return structs.DisplayedWebhook{}, err, true
	}

	var storedWebhook structs.StoredWebhook
	err = doc.DataTo(&storedWebhook)

	if err != nil {
		return structs.DisplayedWebhook{}, errors.New("error using function DataTo()"), true
	}

	if !strings.EqualFold(storedWebhook.Event, eventType) {
		return structs.DisplayedWebhook{}, errors.New("could not find the webhook"), true
	}

	marshalledStoredWebhook, err := json.Marshal(storedWebhook)
	if err != nil {
		return structs.DisplayedWebhook{}, errors.New("error using marshal"), true
	}

	var displayedWebhook structs.DisplayedWebhook

	err = json.Unmarshal(marshalledStoredWebhook, &displayedWebhook)
	if err != nil {
		return structs.DisplayedWebhook{}, errors.New("error using unmarshal"), true
	}
	displayedWebhook.WebHookId = doc.Ref.ID
	return displayedWebhook, nil, true
}

// GetAll webhooks in collection in the DisplayedWebhook format.
//
// Returns:
//
//	[]structs.DisplayedWebhook - an array of all webhooks in human readable struct
//	error - if an error occurred while getting the webhooks
//	an empty array is returned if the collection is not found or the collection is empty.
//
// Example use:
//
//	webhooksFound, err := webhooks.GetAll()
//	if err != nil {
//		 handle error
//	}
//	display webhooks
func (webhooks *firestoreWebhooks) GetAll(eventType string) ([]structs.DisplayedWebhook, error) {

	// TODO: use get all instead of this slow method.

	iter := webhooks.fireStoreClient.Collection(webhooks.collectionName).Documents(webhooks.ctx)
	defer iter.Stop()

	foundWebhooks := []structs.DisplayedWebhook{}

	/// loop through everything in collection
	for {
		doc, err := iter.Next()

		if err == iterator.Done {
			break
		}

		if err != nil {
			log.Println("Failed to iterate: ", err)
			return nil,
				fmt.Errorf("failed to connect to firestore or iterate through collection: %v", err)
		}

		var storedWebhook structs.StoredWebhook
		err = doc.DataTo(&storedWebhook)

		if err != nil {
			return []structs.DisplayedWebhook{}, errors.New("error using function DataTo()")
		}

		if strings.EqualFold(storedWebhook.Event, eventType) {
			marshalledStoredWebhook, err := json.Marshal(storedWebhook)
			if err != nil {
				return []structs.DisplayedWebhook{}, errors.New("error using marshal")
			}

			var displayedWebhook structs.DisplayedWebhook

			err = json.Unmarshal(marshalledStoredWebhook, &displayedWebhook)
			if err != nil {
				return []structs.DisplayedWebhook{}, errors.New("error using unmarshal")
			}
			displayedWebhook.WebHookId = doc.Ref.ID

			foundWebhooks = append(foundWebhooks, displayedWebhook)
		}
	}
	return foundWebhooks, nil
}

//DeleteCollection clears the collection of the current firestoreWebhooks manager
//it is mainly used for testing and cleanup
func (webhooks *firestoreWebhooks) DeleteCollection() error {
	iter := webhooks.fireStoreClient.Collection(webhooks.collectionName).Documents(webhooks.ctx)
	bulkdeleter := webhooks.fireStoreClient.BulkWriter(webhooks.ctx)
	for {
		doc, err := iter.Next()

		if err == iterator.Done {
			break
		}
		_, err = bulkdeleter.Delete(doc.Ref)
		if err != nil {
			return err
		}

	}
	bulkdeleter.Flush()
	return nil
}

// Close the firestore client
// Returns error if operation failed.
func (webhooks *firestoreWebhooks) Close() error {
	return webhooks.fireStoreClient.Close()
}

// Remove a webhook with id
// Returns error if the operation failed.
// Does not return error if the id was not found or the operation succeeded.
func (webhooks *firestoreWebhooks) Remove(id string) error {
	_, err := webhooks.fireStoreClient.Collection(webhooks.collectionName).Doc(id).Delete(webhooks.ctx)

	if err != nil {
		return err
	}
	return nil
}

// InvokeCountryEvent
// Invokes a webhook event. The method should be called every time a country
// is retrieved/called upon. The method will increment the current calls value
// in the firestore.
func (webhooks *firestoreWebhooks) InvokeCountryEvent(country string) {

	// TODO: use sql queries instead
	// TODO: reduce nesting
	iter := webhooks.fireStoreClient.Collection(webhooks.collectionName).Documents(webhooks.ctx)
	defer iter.Stop()

	/// loop through everything in collection
	for {
		doc, err := iter.Next()

		if err == iterator.Done {
			break
		}

		if err != nil {
			log.Printf("failed to connect to firestore or iterate through collection: %v", err)
			return
		}

		var webhook structs.StoredWebhook
		err = doc.DataTo(&webhook)
		if err != nil {
			log.Printf("failed to convert webhook to struct: %v", err)
		}

		if strings.EqualFold(webhook.Country, country) || len(webhook.Country) == 0 {

			_, err := doc.Ref.Update(webhooks.ctx,
				[]firestore.Update{{
					Path: "CurrentCalls", Value: webhook.CurrentCalls + 1}})
			if err != nil {
				log.Printf("failed to update webhook: %v", err)
			}

			if webhook.Calls < 1 {
				log.Printf("invalid webhook calls field."+
					"Value should be nonzero positive, but %d was found.",
					webhook.Calls)
			} else if (webhook.CurrentCalls+1)%webhook.Calls == 0 {
				// Trigger webhook
				responseStruct := struct {
					Webhook_id string `json:"webhook_id"`
					Country    string `json:"country"`
					Calls      int    `json:"calls"`
				}{
					Webhook_id: doc.Ref.ID,
					Country:    webhook.Country,
					Calls:      webhook.CurrentCalls + 1,
				}

				go triggerWebhook(webhook.Url, "application/json", responseStruct)

			}
		}

	}
}

// InvokeEndpointEvent
// Invokes a webhook event. The method should be called every time a endpoint
// is called upon. The method will increment the current calls value
// in the firestore.
func (webhooks *firestoreWebhooks) InvokeEndpointEvent() {

	// TODO: use sql queries instead
	// TODO: reduce nesting
	iter := webhooks.fireStoreClient.Collection(webhooks.collectionName).Documents(webhooks.ctx)
	defer iter.Stop()

	/// loop through everything in collection
	for {
		doc, err := iter.Next()

		if err == iterator.Done {
			break
		}

		if err != nil {
			log.Printf("failed to connect to firestore or iterate through collection: %v", err)
			return
		}

		var webhook structs.StoredWebhook
		err = doc.DataTo(&webhook)
		if err != nil {
			log.Printf("failed to convert webhook to struct: %v", err)
		}

		if strings.EqualFold(constants.ENDPOINT_EVENT, webhook.Event) && len(webhook.Country) == 0 {
			_, err := doc.Ref.Update(webhooks.ctx,
				[]firestore.Update{{
					Path: "CurrentCalls", Value: webhook.CurrentCalls + 1}})
			if err != nil {
				log.Printf("failed to update webhook: %v", err)
			}

			if webhook.Calls < 1 {
				log.Printf("invalid webhook calls field."+
					"Value should be nonzero positive, but %d was found.",
					webhook.Calls)
			} else if (webhook.CurrentCalls+1)%webhook.Calls == 0 {
				// Trigger webhook
				responseStruct := struct {
					Webhook_id string `json:"webhook_id"`
					Calls      int    `json:"calls"`
					EventType  string `json:"EventType"`
				}{
					Webhook_id: doc.Ref.ID,
					Calls:      webhook.CurrentCalls + 1,
					EventType:  webhook.Event,
				}

				go triggerWebhook(webhook.Url, "application/json", responseStruct)
			}

		}

	}
}

//todo look at this method again, might bee a better way to get/return codes

// Status returns a code representing the status of the firestore client,
func (webhooks *firestoreWebhooks) Status() int {
	iter := webhooks.fireStoreClient.Collection(webhooks.collectionName).Documents(webhooks.ctx)
	defer iter.Stop()

	//TODO: Find a way to not get all webhooks.
	_, err := iter.GetAll()

	statusCode := 0
	if err != nil {
		if status.Code(err) == codes.NotFound {
			statusCode = http.StatusNotFound
		} else {
			statusCode = http.StatusServiceUnavailable
		}
	} else {
		statusCode = http.StatusOK
	}
	return statusCode
}

//todo This might want to be changed later as it can be expensive to read every document just to count them.
//todo alternative solutions: store a counter in the database

// CountWebhooks is a method that counts the amount of webhooks in the collection. it does this by counting the amount
// of Documents
func (webhooks *firestoreWebhooks) CountWebHooks() (int, error) {
	iter := webhooks.fireStoreClient.Collection(webhooks.collectionName).Documents(webhooks.ctx)
	defer iter.Stop()
	count := 0
	for {
		_, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Println("Failed to iterate: ", err)
			return -1, fmt.Errorf("failed to connect to firestore or iterate through collection: %v", err)
		}
		count = count + 1
	}
	return count, nil

}

// Tries to make a new connection to the firestore with credential file and
// returns WebhooksStorage pointer if successful.
// error is returned otherwise.
func NewWebhookManager(authenticationFilePath, collectionName string) (WebhookManager, error) {

	storage := firestoreWebhooks{}
	storage.ctx = context.Background()
	storage.collectionName = collectionName

	// Loading credential file that is downloaded from firestore
	sa := option.WithCredentialsFile(authenticationFilePath)
	app, err := firebase.NewApp(storage.ctx, nil, sa)
	if err != nil {
		return nil, fmt.Errorf("error initializing app from firestore: %v", err)
	}

	storage.fireStoreClient, err = app.Firestore(storage.ctx)

	if err != nil {
		return nil, fmt.Errorf("error retrieving client from firestore: %v", err)
	}

	return &storage, nil
}

// convertMapToStruct
// Converts map to struct, returns error if operation not successful.
//
// Example use:
//
//	 err = convertMapToStruct(aMap, &aStruct)
//	 if err != nil {
//		log.Println(err)
//	 }
func convertMapToStruct(m map[string]interface{}, s interface{}) error {
	// map to json
	jsonMap, err := json.Marshal(m)

	if err != nil {
		return err
	}
	// json to struct
	return json.Unmarshal(jsonMap, s)
}

// triggerWebhook
// triggers a webhook by calling given url.
// A post method with content and contentType is sent to url.
func triggerWebhook(url, contentType string, content interface{}) {
	// converting struct to reader
	data, err := json.Marshal(content)
	if err != nil {
		log.Printf("error when invoking: %s, error: %v", url, err)
		return
	}

	// get reader
	reader := bytes.NewBuffer(data)

	// post request to url
	res, err := http.Post(url, contentType, reader)
	if err != nil {
		log.Printf("error when invoking: %s, error: %v", url, err)
		return
	}

	// Read response
	response, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if err != nil {
		log.Println("something is wrong with the invocation: ", err)
		return
	}

	log.Println("Webhook " + url + " invoked. Received status code " +
		strconv.Itoa(res.StatusCode) + " and body: " + string(response))
}
