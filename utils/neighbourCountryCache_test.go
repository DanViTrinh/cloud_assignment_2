package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"log"
	"reflect"
	"testing"
)

// TODO: should be improved only simple tests

func Test_add_and_get_to_cache(t *testing.T) {
	collID := GenerateRandomString(10)
	cache, err := NewCountryCache("../"+constants.FIRESTORE_AUTHENTICATION_PATH, collID)
	if err != nil {
		t.Fatalf(err.Error())
	}
	defer func() {
		err := cache.Clear()
		if err != nil {
			log.Printf("Failed to clear cache : %v \n", collID)
		}
	}()
	border := structs.BorderCountry{
		Name:    structs.Name{Name: "something"},
		Borders: []string{"abs", "abd"},
		Isocode: "asd",
	}
	cache.Set(border)
	got, err := cache.Get(border.Isocode)
	if err != nil {
		t.Fatalf("Fail during getting of cache: %v", err.Error())
	}
	if !reflect.DeepEqual(got, border) {
		t.Errorf("Get and add failed got: %v \n expected: %v", got, border)
	}
}
