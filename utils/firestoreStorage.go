package utils

import (
	"context"
	"fmt"

	firestore "cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TODO: FIND BETTER NAMES

// TODO: adapt for webhook use aswell
// TODO: ? do we even need an interface why not just stick with the struct?
type Storage interface {
	Set(structure interface{}, id string) error
	FetchIntoItem(item interface{}, id string) (error, bool)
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

// FetchIntoItem fetches an item from storage with id and sets it to the
// item in param
//
// Parameters:
//
// item - item to be written to should always be a pointer
// id - id of item
//
// Returns:
//
//	error - if an error occurred while getting the item
//	bool - 	false if the operation went through, but the item was not found.
//			otherwise true is returned.
func (collection *firestoreCollection) FetchIntoItem(item interface{}, id string) (error, bool) {
	res := collection.firestoreClient.Collection(collection.collectionName).Doc(id)

	doc, err := res.Get(collection.ctx)

	if err != nil {
		if status.Code(err) == codes.NotFound {
			return err, false
		}
		return err, true
	}

	err = doc.DataTo(item)

	if err != nil {
		err = fmt.Errorf("failed to convert item from storage"+
			" to item given in param: %v", err)
		return err, true
	}

	return nil, true
}

func InitFirestoreCollection(authenticationFilePath, collectionName string) (Storage, error) {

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
