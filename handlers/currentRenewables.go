package handlers

import (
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
func CurrentRenewablesHandler(httpGet HttpGetFunc) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			CurrentRenewablesHandlerGet(w, r, httpGet)
		default:
			log.Println("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
		}
	}
}

// unwrapCSVData
// Unwraps the data from the CSV file into a countryInfo struct.
func unwrapCSVData(w http.ResponseWriter) []structs.CountryInfo {
	countriesCSV, err := utils.ReadCSVCountries()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when reading CSV file")
		return nil
	}
	unwrap := utils.UnwrapMap(&countriesCSV)
	return unwrap
}

// SearchForAllCountriesCSV
// Searches for countries in the CSV file based on parameter inputs.
func SearchForAllCountriesCSV(year int, country string, w http.ResponseWriter) []structs.CountryInfo {
	var countryInfoFromCSV []structs.CountryInfo
	for _, info := range unwrapCSVData(w) {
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
// Uses the parameter input to search for a country in the API using the alpha code url, if
// unsuccessful, it searches for the country using the country name url.
// If successful, decode and return.
func searchForCountryAPI(country string, w http.ResponseWriter, httpGet HttpGetFunc) []structs.BorderCountry {
	urlCountryAlpha := REST_COUNTRIES_PATH_ALPHA + country
	urlCountryName := REST_COUNTRIES_PATH_NAME + country
	var countryInfoFromAPI []structs.BorderCountry
	//Checks if the input matches either a name or a country code in the CSV file before searching.
	for _, info := range unwrapCSVData(w) {
		if strings.EqualFold(country, info.Name) || strings.EqualFold(country, info.Code) {
			get, err := httpGet(urlCountryAlpha)
			if err == nil && get.StatusCode == http.StatusOK {
				if err := json.NewDecoder(get.Body).Decode(&countryInfoFromAPI); err == nil {
					return countryInfoFromAPI
				}
			}
			get, err = httpGet(urlCountryName)
			if err != nil {
				http.Error(w, http.StatusText(http.StatusGatewayTimeout), http.StatusGatewayTimeout)
				log.Println("Error when calling the restcountries api")
				return nil
			}
			if err := json.NewDecoder(get.Body).Decode(&countryInfoFromAPI); err != nil {
				http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
				log.Println("Error when decoding country info into BorderCountry struct")
				return nil
			}
			if len(countryInfoFromAPI) == 0 {
				return []structs.BorderCountry{}
			}
		}
	}
	return countryInfoFromAPI
}

// searchForBorderingCountriesAPI
// Searches for all the neighbours of the country returned from searchForCountryAPI.
// Returns struct with information of the country itself and all its neighbours.
func searchForBorderingCountriesAPI(country string, w http.ResponseWriter,
	httpGet HttpGetFunc) []structs.BorderCountry {
	countriesInfoFromAPI := searchForCountryAPI(country, w, httpGet)
	var borderingCountries []structs.BorderCountry
	var neighbourInfo []structs.BorderCountry
	for _, countries := range countriesInfoFromAPI {
		searchedCountry := structs.BorderCountry{
			Name:    countries.Name,
			Borders: countries.Borders,
			Isocode: countries.Isocode,
		}
		borderingCountries = append(borderingCountries, searchedCountry)
		for _, neighbour := range countries.Borders {
			urlCountry := REST_COUNTRIES_PATH_ALPHA + neighbour
			get, err := httpGet(urlCountry)
			if err != nil {
				http.Error(w, http.StatusText(http.StatusGatewayTimeout), http.StatusGatewayTimeout)
				log.Println("Error when calling the restcountries api")
				return nil
			}
			if err := json.NewDecoder(get.Body).Decode(&neighbourInfo); err != nil {
				http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
				log.Println("Error when decoding country info into BorderCountry struct")
				return nil
			}
			borderingCountries = append(borderingCountries, neighbourInfo...)
		}
	}
	return borderingCountries
}

// borderingCountriesInfoCSV
// Loops through all the countries in the struct returned from searchForBorderingCountriesAPI.
// If a country in this struct has information that matches a country name and a year in the CSV file,
// get the information from the CSV file, then return a struct with this info.
func borderingCountriesInfoCSV(country string, year int, w http.ResponseWriter,
	httpGet HttpGetFunc) []structs.CountryInfo {
	neighbourInfoFromAPI := searchForBorderingCountriesAPI(country, w, httpGet)
	var countryInfoFromCSV []structs.CountryInfo
	for _, countries := range neighbourInfoFromAPI {
		for _, info := range unwrapCSVData(w) {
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
	if len(countryInfoFromCSV) == 0 {
		return []structs.CountryInfo{}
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
func findMax(w http.ResponseWriter) int {
	info := unwrapCSVData(w)
	if len(info) == 0 {
		return 0
	}
	max := info[0].Year
	for _, data := range info {
		if data.Year > max {
			max = data.Year
		}
	}
	return max
}

// CurrentRenewablesHandlerGet
// Handles user input and encoding of data that is returned to the user.
func CurrentRenewablesHandlerGet(w http.ResponseWriter, r *http.Request,
	httpGet HttpGetFunc) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) != 6 {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		log.Println("Format error, invalid length of request")
		return
	}
	var countryInfo []structs.CountryInfo
	boolVariable, err := getBoolQueryParam(r, "neighbours")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		log.Println("Error when trying to convert string to bool")
		return
	}
	userSearchCountry := pathParts[5]
	if userSearchCountry == "" && boolVariable == false {
		countryInfo = SearchForAllCountriesCSV(findMax(w), "", w)
	} else if userSearchCountry != "" && boolVariable == false {
		countryInfo = SearchForAllCountriesCSV(findMax(w), userSearchCountry, w)
	} else if boolVariable == true {
		countryInfo = borderingCountriesInfoCSV(userSearchCountry, findMax(w), w, httpGet)
	}
	w.Header().Add("content-type", "application/json")
	err = json.NewEncoder(w).Encode(countryInfo)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when trying to encode countryInfo")
		return
	}
}
