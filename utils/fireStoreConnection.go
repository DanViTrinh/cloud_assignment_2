package utils

import (
	"assignment2/constants"
	"context"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var ctx context.Context
var client *firestore.Client


// Tries to make a new connection to the firestore with credential file and 
// returns client pointer if successful. 
// error is returned otherwise.
func NewClient() (*firestore.Client, error) {

	ctx = context.Background()

	// Loading credential file that is downloaded from firestore
	sa := option.WithCredentialsFile(constants.FIRESTORE_AUTHENTICATION_PATH)
	app, err := firebase.NewApp(ctx, nil, sa)
	if err != nil {
		return nil, err
	}

	client, err = app.Firestore(ctx)

	if err != nil {
		return nil, err
	}

	return client, nil
}
