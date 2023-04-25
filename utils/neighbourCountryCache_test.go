package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"testing"
)

func Test_add_to_cache(t *testing.T) {
	cache, err := GetFirestoreNeighbourCountryCache("../"+
		constants.FIRESTORE_AUTHENTICATION_PATH,
		constants.TEST_NEIGHBOUR_COUNTRY_CACHE)
	if err != nil {
		t.Fatal(err.Error())
	}

	border := structs.BorderCountry{
		Name:    structs.Name{Name: "something"},
		Borders: []string{"abs", "abd"},
		Isocode: "NOR",
	}
	err = cache.AddNeighbourCountries(border)
	if err != nil {
		t.Fatal(err.Error())

	}

}
