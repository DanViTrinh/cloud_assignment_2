package utils

import (
	"assignment2/constants"
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

// TODO: move consts out
const collectionName = "webhooks"

// Unified way of accessing webhooks
type WebhooksStorage interface {
	Add(webhook Webhook) (string, error)
	Get(id string) (Webhook, error)
	GetAll() ([]Webhook, error)
}

// TODO: move structs out

// Represents a webhook
type Webhook struct {
	webHookId string `json:"webhook_id,omitempty"`
	url       string `json:"url,omitempty"`
	country   string `json:"country,omitempty"`
	calls     int    `json:"calls,omitempty"`
}

// Represents a firestore storage connection
type firestoreStorage struct {
	fireStoreClient *firestore.Client
	ctx             context.Context
}


// Adds a webhook to firestoreStorage, returns the id if successful. 
// Empty string and error if the operation was not successful.
func (storage *firestoreStorage) Add(webhook Webhook) (string, error) {
	// omits the write time
	id, _, err := storage.fireStoreClient.Collection(collectionName).
		Add(storage.ctx, webhook)
	if err != nil {
		return "" ,err;
	}
	return id.ID, nil;
}

// TODO: Fill body for functions

func (connection *firestoreStorage) Get(id string) (Webhook, error) {
	return Webhook{}, nil
}

func (connection *firestoreStorage) GetAll() ([]Webhook, error) {
	return nil, nil
}

// Tries to make a new connection to the firestore with credential file and
// returns WebhooksStorage pointer if successful.
// error is returned otherwise.
func NewWebhooksStorage() (WebhooksStorage, error) {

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
