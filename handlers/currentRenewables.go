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

func CurrentRenewablesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		CurrentRenewablesHandlerGet(w, r)
	default:
		log.Println("No implementation for method " + r.Method)
		http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
	}
}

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

func searchForCountryAPI(country string, w http.ResponseWriter) []structs.BorderCountry {
	urlCountryAlpha := REST_COUNTRIES_PATH_ALPHA + country
	urlCountryName := REST_COUNTRIES_PATH_NAME + country
	var countryInfoFromAPI []structs.BorderCountry

	get, err := http.Get(urlCountryAlpha)
	if err == nil && get.StatusCode == http.StatusOK {
		if err := json.NewDecoder(get.Body).Decode(&countryInfoFromAPI); err == nil {
			return countryInfoFromAPI
		}
	}
	get, err = http.Get(urlCountryName)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		log.Println("Error when calling the restcountries api")
		return nil
	}
	if err := json.NewDecoder(get.Body).Decode(&countryInfoFromAPI); err != nil {
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		log.Println("Error when decoding country info into BorderCountry struct")
		return nil
	}
	return countryInfoFromAPI
}

func searchForBorderingCountriesAPI(country string, w http.ResponseWriter) []structs.BorderCountry {
	countriesInfoFromAPI := searchForCountryAPI(country, w)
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
			get, err := http.Get(urlCountry)
			if err != nil {
				http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
				log.Println("Error when calling the restcountries api")
				return nil
			}
			if err := json.NewDecoder(get.Body).Decode(&neighbourInfo); err != nil {
				http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
				log.Println("Error when decoding country info into BorderCountry struct")
				return nil
			}
			borderingCountries = append(borderingCountries, neighbourInfo...)
		}
	}
	return borderingCountries
}

func borderingCountriesInfoCSV(country string, year int, w http.ResponseWriter) []structs.CountryInfo {
	var countryInfoFromCSV []structs.CountryInfo
	neighbourInfoFromAPI := searchForBorderingCountriesAPI(country, w)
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

func searchForNeighbourCountriesCSV(year int, country string, w http.ResponseWriter) []structs.CountryInfo {
	var countryInfoFromCSV []structs.CountryInfo
	for _, info := range unwrapCSVData(w) {
		if strings.EqualFold(info.Code, country) || strings.EqualFold(info.Name, country) {
			countryInfoFromCSV = borderingCountriesInfoCSV(country, year, w)
		}
	}
	if len(countryInfoFromCSV) == 0 {
		return []structs.CountryInfo{}
	}
	return countryInfoFromCSV
}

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

func CurrentRenewablesHandlerGet(w http.ResponseWriter, r *http.Request) {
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
		countryInfo = SearchForAllCountriesCSV(2021, "", w)
	} else if userSearchCountry != "" && boolVariable == false {
		countryInfo = SearchForAllCountriesCSV(2021, userSearchCountry, w)
	} else if boolVariable == true {
		countryInfo = searchForNeighbourCountriesCSV(2021, userSearchCountry, w)
	}
	w.Header().Add("content-type", "application/json")
	err = json.NewEncoder(w).Encode(countryInfo)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when trying to encode countryInfo")
		return
	}
}
