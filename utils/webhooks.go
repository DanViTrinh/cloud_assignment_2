package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"context"
	"encoding/json"
	"fmt"
	"log"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TODO: move consts out
const collectionName = "webhooks"

// Unified way of accessing webhooks
type WebhookManager interface {
	Add(webhook structs.StoredWebhook) (string, error)
	Get(id string) (structs.DisplayedWebhook, error, bool)
	GetAll() ([]structs.DisplayedWebhook, error)
	Close() error
}

// Represents a firestore storage connection
type firestoreStorage struct {
	fireStoreClient *firestore.Client
	ctx             context.Context
}

// Adds a webhook to firestoreStorage, returns the id if successful.
// Empty string and error if the operation was not successful.
func (webhooks *firestoreStorage) Add(webhook structs.StoredWebhook) (string, error) {
	// omits the write time
	id, _, err := webhooks.fireStoreClient.Collection(collectionName).
		Add(webhooks.ctx, webhook)
	if err != nil {
		return "", err
	}
	return id.ID, nil
}

// TODO: Fill body for functions

// Getting one DisplayedWebhook struct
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
//		webhook, err, ok := webhooks.Get(id)
//		if err != nil {
//			if !ok {
//				handle no webhooks found
//			}
//			handle general error
//	}
func (webhooks *firestoreStorage) Get(id string) (structs.DisplayedWebhook, error, bool) {

	res := webhooks.fireStoreClient.Collection(collectionName).Doc(id)

	doc, err := res.Get(webhooks.ctx)

	if err != nil {
		if status.Code(err) == codes.NotFound {
			return structs.DisplayedWebhook{}, err, false
		}
		return structs.DisplayedWebhook{}, err, true
	}

	m := doc.Data()

	var webhook structs.DisplayedWebhook
	webhook.WebHookId = doc.Ref.ID

	err = convertMapToStruct(m, &webhook)
	if err != nil {
		return structs.DisplayedWebhook{},
			fmt.Errorf("failed to convert webhook map to struct: %v", err),
			true
	}

	return webhook, nil, true
}

func (webhooks *firestoreStorage) GetAll() ([]structs.DisplayedWebhook, error) {

	// TODO: use get all instead of this slow method.

	iter := webhooks.fireStoreClient.Collection(collectionName).Documents(webhooks.ctx)

	// foundWebhooks := []structs.DisplayedWebhook{}

	/// loop through everything in collection
	for {
		doc, err := iter.Next()

		if err == iterator.Done {
			break
		}

		if err != nil {
			log.Println("Failed to iterate: ", err)
			return nil, nil
		}

		m := doc.Data()
		// var webhook structs.DisplayedWebhook

		log.Println(m)
	}
	return nil, nil

}

// Closes the firestore client
// Returns error if operation failed.
func (webhooks *firestoreStorage) Close() error {
	return webhooks.fireStoreClient.Close()
}

// Tries to make a new connection to the firestore with credential file and
// returns WebhooksStorage pointer if successful.
// error is returned otherwise.
func NewWebhookManager() (WebhookManager, error) {

	storage := firestoreStorage{}
	storage.ctx = context.Background()

	// Loading credential file that is downloaded from firestore
	sa := option.WithCredentialsFile(constants.FIRESTORE_AUTHENTICATION_PATH)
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
