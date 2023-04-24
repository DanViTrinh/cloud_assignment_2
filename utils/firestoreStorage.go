package utils

import (
	"context"
	"fmt"

	firestore "cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

// TODO: FIND BETTER NAMES

// TODO: adapt for webhook use aswell
// TODO: ? do we even need an interface why not just stick with the struct?
type Storage interface {
	Set(structure interface{}, id string) error
	Get(id string) (interface{}, error, bool)
}

// A single firestore collection
type firestoreCollection struct {
	firestoreClient *firestore.Client
	ctx             context.Context
	collectionName  string
}

// Set a new item to the collection with id and a struct.
// An id is requireed for set.
func (collection *firestoreCollection) Set(item interface{}, id string) error {
	// ommits the write time
	_, err := collection.firestoreClient.
		Collection(collection.collectionName).Doc(id).Set(collection.ctx, item)

	if err != nil {
		return fmt.Errorf("error adding item to storage: %v", err)
	}

	return nil
}

// Get from firestore collection with id.
//
// Parameters:
//
// id - id of item
//
// Returns:
//
//	interface{} - item
//	error - if an error occurred while getting the item
//	bool - 	false if the operation went through, but the item was not found.
//			otherwise true is returned.
func (collection *firestoreCollection) Get(id string) (interface{}, error, bool) {
	return nil, nil, false
}

func GetFirestoreCollection(authenticationFilePath, collectionName string) (Storage, error) {

	storage := firestoreCollection{}
	storage.ctx = context.Background()
	storage.collectionName = collectionName

	sa := option.WithCredentialsFile(authenticationFilePath)
	app, err := firebase.NewApp(storage.ctx, nil, sa)
	if err != nil {
		return nil, fmt.Errorf("error initializing app from firestore: %v", err)
	}

	storage.firestoreClient, err = app.Firestore(storage.ctx)

	if err != nil {
		return nil, fmt.Errorf("error retrieving client from firestore: %v", err)
	}

	return &storage, nil
}
