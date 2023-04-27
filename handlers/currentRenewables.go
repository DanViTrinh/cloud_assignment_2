package handlers

import (
	"assignment2/constants"
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// CurrentRenewablesHandler
// Handles different http methods, only http.MethodGet has functionality.
func CurrentRenewablesHandler(webhooks utils.WebhookManager, cache utils.NeighbourCountryCache, httpGet HttpGetFunc) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			webhooks.InvokeEndpointEvent()
			CurrentRenewablesHandlerGet(w, r, webhooks, httpGet, cache)
		default:
			log.Printf("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
		}
	}
}

// SearchForAllCountriesCSV
// Searches for countries in the CSV file based on parameter inputs.
func SearchForAllCountriesCSV(year int, country string) []structs.CountryInfo {
	var countryInfoFromCSV []structs.CountryInfo
	countryInfoSlice, err := utils.UnwrapCSVData()
	if err != nil {
		return nil
	}
	for _, info := range countryInfoSlice {
		if info.Year == year && (country == "" || strings.EqualFold(info.Code, country) ||
			strings.EqualFold(info.Name, country)) {
			countryInfoFromCSV = append(countryInfoFromCSV, structs.CountryInfo{
				Name:      info.Name,
				Code:      info.Code,
				Year:      info.Year,
				Renewable: info.Renewable,
			})
		}
	}
	if len(countryInfoFromCSV) == 0 {
		return []structs.CountryInfo{}
	}
	return countryInfoFromCSV
}

// searchForCountryAPI
// Checks cache first, if the country is not there, it searches with alpha code,
// if that fails, searches with the name. At the end the country is cached.
func searchForCountryAPI(country string, w http.ResponseWriter, httpGet HttpGetFunc, cache utils.NeighbourCountryCache) []structs.BorderCountry {
	var countryInfoFromAPI []structs.BorderCountry
	countryCache, err := cache.Get(country)
	if err == nil {
		//add country to array and return early
		countryInfoFromAPI = append(countryInfoFromAPI, countryCache)
		return countryInfoFromAPI
	}
	get, err := httpGet(constants.REST_COUNTRIES_PATH_ALPHA + country)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusGatewayTimeout), http.StatusGatewayTimeout)
		log.Printf("Error when calling the restcountries api :%v", err)
		return nil
	}
	if get.StatusCode != http.StatusOK {
		// If the country was not found with the alpha endpoint, try the name endpoint.
		get, err = httpGet(constants.REST_COUNTRIES_PATH_NAME + country + constants.FULLTEXT_TRUE)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusGatewayTimeout), http.StatusGatewayTimeout)
			log.Printf("Error when calling the restcountries api: :%v", err)
			return nil
		}
		if get.StatusCode != http.StatusOK {
			return []structs.BorderCountry{}
		}
	}
	if err := json.NewDecoder(get.Body).Decode(&countryInfoFromAPI); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Printf("Error when decoding country info into BorderCountry struct: %v", err)
		return nil
	}
	cache.Set(countryInfoFromAPI[0])
	return countryInfoFromAPI
}

// searchForBorderingCountriesAPI
// Searches for all the neighbours of the country returned from searchForCountryAPI in the cache first,
// if that fails, it searches for them in the API and returns a struct with information of the country
// itself and all its neighbours. Afterwards it caches the countries.
func searchForBorderingCountriesAPI(country string, w http.ResponseWriter,
	httpGet HttpGetFunc, cache utils.NeighbourCountryCache) []structs.BorderCountry {
	countriesInfoFromAPI := searchForCountryAPI(country, w, httpGet, cache)
	if len(countriesInfoFromAPI) == 0 {
		return []structs.BorderCountry{}
	}
	var borderingCountries []structs.BorderCountry
	for _, countries := range countriesInfoFromAPI {
		searchedCountry := structs.BorderCountry{
			Name:    countries.Name,
			Borders: countries.Borders,
			Isocode: countries.Isocode,
		}
		borderingCountries = append(borderingCountries, searchedCountry)
		for _, neighbour := range countries.Borders {
			var neighbourCountries []structs.BorderCountry
			country, err := cache.Get(neighbour)
			if err == nil {
				neighbourCountries = append(neighbourCountries, country)
			} else {
				urlCountry := constants.REST_COUNTRIES_PATH_ALPHA + neighbour
				get, err := httpGet(urlCountry)
				if err != nil {
					http.Error(w, http.StatusText(http.StatusGatewayTimeout), http.StatusGatewayTimeout)
					log.Printf("Error when calling the restcountries api: %v", err)
					return nil
				}
				if err := json.NewDecoder(get.Body).Decode(&neighbourCountries); err != nil {
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
					log.Printf("Error when decoding country info into BorderCountry struct: %v", err)
					return nil
				}
				cache.Set(neighbourCountries[0])
			}
			borderingCountries = append(borderingCountries, neighbourCountries...)
		}
	}
	if len(borderingCountries) == 0 {
		return []structs.BorderCountry{}
	}
	return borderingCountries
}

// borderingCountriesInfoCSV
// Loops through all the countries in the struct returned from searchForBorderingCountriesAPI.
// If a country in this struct has information that matches a country name and a year in the CSV file,
// get the information from the CSV file, then return a struct with this info.
func borderingCountriesInfoCSV(country string, year int, w http.ResponseWriter, httpGet HttpGetFunc, cache utils.NeighbourCountryCache) []structs.CountryInfo {
	neighbourInfoFromAPI := searchForBorderingCountriesAPI(country, w, httpGet, cache)
	if len(neighbourInfoFromAPI) == 0 {
		return []structs.CountryInfo{}
	}
	var countryInfoFromCSV []structs.CountryInfo
	countryInfoSlice, err := utils.UnwrapCSVData()
	if err != nil {
		return nil
	}
	for _, countries := range neighbourInfoFromAPI {
		for _, info := range countryInfoSlice {
			if strings.EqualFold(countries.Name.Name, info.Name) && year == info.Year {
				countryInfoFromCSV = append(countryInfoFromCSV, structs.CountryInfo{
					Name:      info.Name,
					Code:      info.Code,
					Year:      info.Year,
					Renewable: info.Renewable,
				})
			}
		}
	}
	return countryInfoFromCSV
}

// getBoolQueryParam
// Function that handles the optional neighbours bool parameter.
func getBoolQueryParam(r *http.Request, paramName string) (bool, error) {
	queryValues := r.URL.Query()
	neighbourBoolVariable := queryValues.Get(paramName)
	if neighbourBoolVariable == "" {
		return false, nil
	}
	boolVariable, err := strconv.ParseBool(neighbourBoolVariable)
	if err != nil {
		return false, err
	}
	return boolVariable, nil
}

// findMax
// Function that finds the maximum year in the CSV file.
func findMax() (int, error) {
	countryInfoSlice, err := utils.UnwrapCSVData()
	if err != nil {
		return 0, err
	}
	if len(countryInfoSlice) == 0 {
		return 0, nil
	}
	max := countryInfoSlice[0].Year
	for _, data := range countryInfoSlice {
		if data.Year > max {
			max = data.Year
		}
	}
	return max, nil
}

// CurrentRenewablesHandlerGet
// Handles user input and encoding of data that is returned to the user.
func CurrentRenewablesHandlerGet(w http.ResponseWriter, r *http.Request, webhooks utils.WebhookManager, httpGet HttpGetFunc, cache utils.NeighbourCountryCache) {
	pathParts := strings.Split(strings.TrimSuffix(r.URL.Path, "/"), "/")
	if len(pathParts) != 6 {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		log.Printf("Format error, invalid length of request")
		return
	}
	var countryInfo []structs.CountryInfo
	showNeighbourStats, err := getBoolQueryParam(r, "neighbours")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		log.Printf("Error when trying to convert string to bool: %v", err)
		return
	}
	userSearchCountry := pathParts[5]
	maxYear, err := findMax()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		log.Printf("Error when trying to find the max year in the CSV file: %v", err)
		return
	}
	if userSearchCountry == "" && !showNeighbourStats {
		countryInfo = SearchForAllCountriesCSV(maxYear, "")
	} else if userSearchCountry != "" && !showNeighbourStats {
		countryInfo = SearchForAllCountriesCSV(maxYear, userSearchCountry)
	} else if showNeighbourStats {
		countryInfo = borderingCountriesInfoCSV(userSearchCountry, maxYear, w, httpGet, cache)
	}
	for _, countries := range countryInfo {
		go webhooks.InvokeCountryEvent(countries.Code)
	}
	w.Header().Add("content-type", "application/json")
	err = json.NewEncoder(w).Encode(countryInfo)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Printf("Error when trying to encode countryInfo: %v", err)
		return
	}
}
