package utils

import (
	"assignment2/structs"
	"errors"
	"log"
)

// cache does always returns error this is for when you don't want to use cache

type dummyCache struct{}

func (cache dummyCache) Get(alpha3code string) (structs.BorderCountry, error) {
	return structs.BorderCountry{}, errors.New("dummy cache get does nothing")
}

func (cache dummyCache) Set(border structs.BorderCountry) {
	log.Println("dummy cache set does nothing")
}

func (cache dummyCache) Clear() error {
	return errors.New("dummy cache, clear does nothing")
}

func (cache dummyCache) Close() error {
	return errors.New("dummy cache, close does nothing")
}

func GetDummyCache() NeighbourCountryCache {
	return &dummyCache{}
}
