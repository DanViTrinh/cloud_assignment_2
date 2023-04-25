package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"errors"
	"fmt"
	"time"
)

// TODO: RENAME
type NeighbourCountryCache struct {
	storage Storage
}

// GetNeighbourCountries retrieves a neigbhour country from the cache.
// If it is not available or an error occured it will return an errror
func (cache *NeighbourCountryCache) GetNeighbourCountries(alpha3code string) (structs.BorderCountry, error) {

	var cachedCountry structs.CachedNeigbhourCountry

	// ? ignore whether the item is found for now
	err, _ := cache.storage.FetchIntoItem(&cachedCountry, alpha3code)
	if err != nil {
		return structs.BorderCountry{}, fmt.Errorf("failed to fetch cache: %v", err)
	}

	// check if the cached border country is recent enough
	if time.Since(cachedCountry.DateAdded) > constants.UPDATE_TIME_FOR_BORDER_COUNTRY_CACHE {
		return structs.BorderCountry{}, errors.New("the item found in cache is too old ")
	}

	borderCountry := cachedCountry.Item

	return borderCountry, nil
}

// AddNeighbourCountries adds a BoderCountry to the cache.
func (cache *NeighbourCountryCache) AddNeighbourCountries(boderCountry structs.BorderCountry) error {
	// ? IS THIS STORING TOO MUCH DATA
	cachedItem := structs.CachedNeigbhourCountry{
		DateAdded: time.Now(),
		Item:      boderCountry,
	}
	err := cache.storage.Set(cachedItem, boderCountry.Isocode)
	if err != nil {
		return fmt.Errorf("failed to add neibhour country to cache: %v", err)
	}

	return nil
}

func GetFirestoreNeighbourCountryCache(authenticationFilePath, cacheCollectionName string) (*NeighbourCountryCache, error) {
	storage, err := InitFirestoreCollection(authenticationFilePath, cacheCollectionName)
	if err != nil {
		return nil, fmt.Errorf("error initializing country cache: %v", err)
	}

	cache := NeighbourCountryCache{storage}

	return &cache, nil
}
