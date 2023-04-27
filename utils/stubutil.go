package utils

import (
	"assignment2/structs"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// ArrayToHttpResp converts an array of any type to a http response
func ArrayToHttpResp(array interface{}, statusCode int) (*http.Response, error) {
	buf := new(bytes.Buffer)
	err := json.NewEncoder(buf).Encode(array)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode: statusCode,
		Header:     map[string][]string{"content-type": {"application/json"}},
		Body:       io.NopCloser(buf)}, nil
}

// StubRestCountriesGet a method that takes an array with countries and returns
// a method stubs the restCountriesAPI
func StubRestCountriesGet(data []structs.BorderCountry) func(url string) (*http.Response, error) {
	return func(url string) (*http.Response, error) {
		var countries []structs.BorderCountry
		split := strings.Split(url, "/")
		endpoint := split[len(split)-2]
		query := split[len(split)-1]
		if strings.Contains(query, "?") {
			query = strings.Split(query, "?")[0]
		}
		if endpoint == "alpha" {
			countries = getCountryByCode(&data, query)

		} else if endpoint == "name" {
			countries = getCountryByName(&data, query)
		}
		if len(countries) == 0 {
			return ArrayToHttpResp(nil, http.StatusNotFound)
		}
		return ArrayToHttpResp(countries, http.StatusOK)
	}

}

//getCountryByCode returns a country matching a code
func getCountryByCode(countries *[]structs.BorderCountry, query string) []structs.BorderCountry {
	output := make([]structs.BorderCountry, 0)
	for _, v := range *countries {
		if strings.EqualFold(v.Isocode, query) {
			output = append(output, v)
		}
	}
	return output
}

//getCountryByName returns a country matching a name
func getCountryByName(countries *[]structs.BorderCountry, query string) []structs.BorderCountry {
	output := make([]structs.BorderCountry, 0)
	for _, v := range *countries {
		if v.Name.Name == query {
			output = append(output, v)
		}
	}
	return output
}
