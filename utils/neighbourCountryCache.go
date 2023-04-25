package utils

import (
	"assignment2/structs"
	"fmt"
	"time"
)

// TODO: RENAME
type NeighbourCountryCache struct {
	storage Storage
}

// TODO: ADD TIME

func (cache *NeighbourCountryCache) GetNeighbourCountries(alpha3code string) (structs.BorderCountry, error) {

	var cachedCountry structs.CachedNeigbhourCountry

	// ? ignore whether the item is found for now
	err, _ := cache.storage.FetchIntoItem(&cachedCountry, alpha3code)
	if err != nil {
		return structs.BorderCountry{}, fmt.Errorf("failed to fetch cache: %v", err)
	}
	borderCountry := cachedCountry.Item

	return borderCountry, nil
}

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
