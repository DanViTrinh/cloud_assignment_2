package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// NeighbourCountryCache is a struct for neighbour country cache
type NeighbourCountryCache interface {
	Get(alpha3code string) (structs.BorderCountry, error)
	Set(borderCountry structs.BorderCountry)
	Clear() error
	Close() error
}

// firestoreCountryCache is a struct for firestore country cache
type firestoreCountryCache struct {
	firestoreClient *firestore.Client
	ctx             context.Context
	collectionName  string
}

// Get retrieves a neighbour country from the cache.
// If it is not available or an error occurred it will return an error
func (cache *firestoreCountryCache) Get(alpha3code string) (structs.BorderCountry, error) {

	res := cache.firestoreClient.Collection(cache.collectionName).Doc(alpha3code)

	doc, err := res.Get(cache.ctx)

	if err != nil {
		return structs.BorderCountry{}, fmt.Errorf("failed to retrieve from cache: %v", err)
	}

	var cachedCountry structs.CachedNeighbourCountry

	err = doc.DataTo(&cachedCountry)

	if err != nil {
		newErr := fmt.Errorf("failed to convert cached country from storage: %v", err)
		return structs.BorderCountry{}, newErr
	}

	// check if the cached border country is recent enough
	if time.Since(cachedCountry.DateAdded) > constants.UPDATE_TIME_FOR_BORDER_COUNTRY_CACHE {
		return structs.BorderCountry{}, errors.New("the item found in cache is too old ")
	}

	return cachedCountry.Item, nil

}

// Set adds a borderCountry to the cache.
func (cache *firestoreCountryCache) Set(borderCountry structs.BorderCountry) {

	cachedItem := structs.CachedNeighbourCountry{
		DateAdded: time.Now(),
		Item:      borderCountry,
	}

	// omits the write-time
	_, err := cache.firestoreClient.
		Collection(cache.collectionName).Doc(borderCountry.Isocode).
		Set(cache.ctx, cachedItem)

	if err != nil {
		log.Printf("error adding item to storage: %v", err)
	}

}

// Clear clears the collection of the current cached borders.
// It is mainly used for testing and cleanup
func (cache *firestoreCountryCache) Clear() error {

	iter := cache.firestoreClient.Collection(cache.collectionName).Documents(cache.ctx)
	bulkRemover := cache.firestoreClient.BulkWriter(cache.ctx)
	for {
		doc, err := iter.Next()

		if err == iterator.Done {
			break
		}
		_, err = bulkRemover.Delete(doc.Ref)
		if err != nil {
			return err
		}

	}
	bulkRemover.Flush()
	return nil
}

// Close closes the firestore country cache
func (cache *firestoreCountryCache) Close() error {
	return cache.firestoreClient.Close()
}

// NewCountryCache gives you a new manager for caching countries in firestore.
// If it fails to initialize or retrieve, it returns nil with an appropriate error message.
func NewCountryCache(authenticationFilePath, collectionName string) (NeighbourCountryCache, error) {
	cache := firestoreCountryCache{}
	cache.ctx = context.Background()
	cache.collectionName = collectionName

	sa := option.WithCredentialsFile(authenticationFilePath)
	app, err := firebase.NewApp(cache.ctx, nil, sa)
	if err != nil {
		return nil, fmt.Errorf("error initializing app from firestore: %v", err)
	}

	cache.firestoreClient, err = app.Firestore(cache.ctx)

	if err != nil {
		return nil, fmt.Errorf("error retrieving client from firestore: %v", err)
	}

	return &cache, nil
}
