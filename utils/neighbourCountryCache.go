package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	firestore "cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

// TODO: RENAME

type NeighbourCountryCache interface {
	Get(alpha3code string) (structs.BorderCountry, error)
	Set(borderCountry structs.BorderCountry)
}
type firestoreCountryCache struct {
	firestoreClient *firestore.Client
	ctx             context.Context
	collectionName  string
}

// GetNeighbourCountries retrieves a neigbhour country from the cache.
// If it is not available or an error occured it will return an errror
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

// AddNeighbourCountries adds a BoderCountry to the cache.
func (cache *firestoreCountryCache) Set(boderCountry structs.BorderCountry) {

	cachedItem := structs.CachedNeighbourCountry{
		DateAdded: time.Now(),
		Item:      boderCountry,
	}

	// ommits the write time
	_, err := cache.firestoreClient.
		Collection(cache.collectionName).Doc(boderCountry.Isocode).
		Set(cache.ctx, cachedItem)

	if err != nil {
		log.Printf("error adding item to storage: %v", err)
	}

}

func GetCountryCache(authenticationFilePath, collectionName string) (NeighbourCountryCache, error) {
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
