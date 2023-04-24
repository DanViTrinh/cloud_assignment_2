package utils

import (
	"context"
	"fmt"

	firestore "cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

// TODO: adapt for webhook use aswell
// TODO: ? do we even need an interface why not just stick with the struct?
type Storage interface {
	Set(structure interface{}) error
	Get(id string) (interface{}, error, bool)
}

// A single firestore collection
type firestoreCollection struct {
	firestoreClient *firestore.Client
	ctx             context.Context
	collectionName  string
}

func (collection *firestoreCollection) Set(interface{}) error {
	return nil
}

func (collection *firestoreCollection) Get(id string) (interface{}, error, bool)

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
