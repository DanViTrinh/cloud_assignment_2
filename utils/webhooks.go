package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// TODO: move consts out
const collectionName = "webhooks"

// Unified way of accessing webhooks
type WebhooksStorage interface {
	Add(webhook structs.StoredWebhook) (string, error)
	Get(id string) (structs.StoredWebhook, error)
	GetAll() ([]structs.StoredWebhook, error)
	Close() error
}

// Represents a firestore storage connection
type firestoreStorage struct {
	fireStoreClient *firestore.Client
	ctx             context.Context
}

// Adds a webhook to firestoreStorage, returns the id if successful.
// Empty string and error if the operation was not successful.
func (storage *firestoreStorage) Add(webhook structs.StoredWebhook) (string, error) {
	// omits the write time
	id, _, err := storage.fireStoreClient.Collection(collectionName).
		Add(storage.ctx, webhook)
	if err != nil {
		return "", err
	}
	return id.ID, nil
}

// TODO: Fill body for functions

// Getting one single DisplayedWebhook struct.
// id input is needed. The id is the webhook id, this id was displayed when the
// webhook was created. Returns an empty struct and an error if no webhook was
// found.
func (connection *firestoreStorage) Get(id string) (structs.StoredWebhook, error) {

	res := connection.fireStoreClient.Collection(collectionName).Doc(id)

	doc, err := res.Get(connection.ctx)

	if err != nil {
		return structs.StoredWebhook{}, err
	}

	m := doc.Data()

	log.Println(m)
	return structs.StoredWebhook{}, nil
}

func (connection *firestoreStorage) GetAll() ([]structs.StoredWebhook, error) {

	iter := connection.fireStoreClient.Collection(collectionName).Documents(connection.ctx)

	for {
		doc, err := iter.Next()

		if err == iterator.Done {
			break
		}

		if err != nil {
			log.Println("Failed to iterate: %v", err)
			return nil, nil
		}

		m := doc.Data()

		log.Println(m)
	}
	return nil, nil

}

// Closes the firestore client
// Returns error if operation failed.
func (connection *firestoreStorage) Close() error {
	return connection.fireStoreClient.Close()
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

// TODO: Discuss: why bother with struct when map is just is much more simple

// returns a readable webhook from webhook map. A map is usually returned from
// storages like firestore. This needs to be converted to a displayable struct.
// Like the struct DisplayedWebhook.
func getReadableWebhook(mapWebhook map[string]string) structs.DisplayedWebhook {
	// TODO: fill in body
	return structs.DisplayedWebhook{}
}
