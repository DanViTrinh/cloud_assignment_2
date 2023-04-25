package utils

import (
	"assignment2/structs"
	"fmt"
)

// TODO: RENAME
//
//	type CountryCache interface {
//		AddNeighbourCountries(borderCountry structs.BorderCountry) error
//		GetNeighbourCountries(alpha3code string) structs.BorderCountry
//	}
type NeighbourCountryCache struct {
	storage Storage
}

func (cache *NeighbourCountryCache) GetNeighbourCountries(alpha3code string) structs.BorderCountry {

	return structs.BorderCountry{}
}

func (cache *NeighbourCountryCache) AddNeighbourCountries(boderCountry structs.BorderCountry) error {
	// ? IS THIS STORING TOO MUCH DATA
	err := cache.storage.Set(boderCountry, boderCountry.Isocode)
	if err != nil {
		return fmt.Errorf("failed to add neibhour country to cache: %v", err)
	}

	return nil
}

// func GetFirestoreNeighbourCountryCache(authenticationFilePath, cacheCollectionName string) (CountryCache, error) {
func GetFirestoreNeighbourCountryCache(authenticationFilePath, cacheCollectionName string) (*NeighbourCountryCache, error) {
	storage, err := InitFirestoreCollection(authenticationFilePath, cacheCollectionName)
	if err != nil {
		return nil, fmt.Errorf("error initializing country cache: %v", err)
	}

	cache := NeighbourCountryCache{storage}

	return &cache, nil
}
