package utils

// TODO: should be improved only simple tests

// func Test_add_to_cache(t *testing.T) {
// cache, err := GetCountryCache("../"+
// 	constants.FIRESTORE_AUTHENTICATION_PATH,
// 	constants.TEST_NEIGHBOUR_COUNTRY_CACHE)
// if err != nil {
// 	t.Fatal(err.Error())
// }
//
// border := structs.BorderCountry{
// 	Name:    structs.Name{Name: "something"},
// 	Borders: []string{"abs", "abd"},
// 	Isocode: "NOR",
// }
// cache.Set(border)

// }

//
// func Test_get_existing_cache(t *testing.T) {
// 	cache, err := GetFirestoreNeighbourCountryCache("../"+
// 		constants.FIRESTORE_AUTHENTICATION_PATH,
// 		constants.TEST_NEIGHBOUR_COUNTRY_CACHE)
// 	if err != nil {
// 		t.Fatal(err.Error())
// 	}
//
// 	border := structs.BorderCountry{
// 		Name:    structs.Name{Name: "something"},
// 		Borders: []string{"abs", "abd"},
// 		Isocode: "TEST",
// 	}
//
// 	cache.AddNeighbourCountries(border)
//
// 	newBorder, err2 := cache.GetNeighbourCountries(border.Isocode)
// 	if err2 != nil {
// 		t.Fatal(err2.Error())
// 	}
//
// 	if newBorder.Name.Name != border.Name.Name {
// 		t.Fatal(err.Error())
// 	}
//
// 	if newBorder.Isocode != border.Isocode {
// 		t.Fatal(err.Error())
// 	}
//
// }
//
// func Test_get_non_existing_cache(t *testing.T) {
// 	cache, err := GetFirestoreNeighbourCountryCache("../"+
// 		constants.FIRESTORE_AUTHENTICATION_PATH,
// 		constants.TEST_NEIGHBOUR_COUNTRY_CACHE)
// 	if err != nil {
// 		t.Fatal(err.Error())
// 	}
//
// 	_, err = cache.GetNeighbourCountries("NOT AN ISOCODE")
//
// 	if err == nil {
// 		t.Fatal("Should fail when the country does not exist")
// 	}
//
// }
//
