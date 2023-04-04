package handlers

import (
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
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

func SearchForAllCountriesCSV(year int, country string, w http.ResponseWriter) []structs.CountryInfo {
	countriesCSV, err := utils.ReadCSVCountries()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when reading CSV file")
		return nil
	}
	var countryInfoFromCSV []structs.CountryInfo
	for _, countries := range countriesCSV {
		for _, info := range countries {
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
	for _, country := range countriesInfoFromAPI {
		for _, neighbour := range country.Borders {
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
	countriesCSV, err := utils.ReadCSVCountries()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when reading CSV file")
		return nil
	}
	var countryInfoFromCSV []structs.CountryInfo
	neighbourInfoFromAPI := searchForBorderingCountriesAPI(country, w)
	for _, country := range neighbourInfoFromAPI {
		for _, countries := range countriesCSV {
			for _, info := range countries {
				if strings.EqualFold(country.Name.Name, info.Name) && year == info.Year {
					countryInfoFromCSV = append(countryInfoFromCSV, structs.CountryInfo{
						Name:      info.Name,
						Code:      info.Code,
						Year:      info.Year,
						Renewable: info.Renewable,
					})
				}
			}
		}
	}
	return countryInfoFromCSV
}

func searchForNeighbourCountriesCSV(year int, country string, w http.ResponseWriter) []structs.CountryInfo {
	countries, err := utils.ReadCSVCountries()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Printf("Error when reading CSV file")
		return nil
	}
	var countryInfoFromCSV []structs.CountryInfo
	for _, countries := range countries {
		for _, info := range countries {
			if strings.EqualFold(info.Code, country) || strings.EqualFold(info.Name, country) {
				countryInfoFromCSV = borderingCountriesInfoCSV(country, year, w)
			}
		}
	}
	if len(countryInfoFromCSV) == 0 {
		return []structs.CountryInfo{}
	}
	return countryInfoFromCSV
}

func CurrentRenewablesHandlerGet(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) != 6 {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		log.Println("Format error, invalid length of request")
		return
	}
	var countryInfo []structs.CountryInfo
	queryValues := r.URL.Query()
	neighbourBoolVariable := queryValues.Get("neighbours")
	boolVariable := false
	if neighbourBoolVariable != "" {
		var err error
		boolVariable, err = strconv.ParseBool(neighbourBoolVariable)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			log.Println("Error when trying to convert string to bool")
			return
		}
	}
	userSearchCountry := url.QueryEscape(pathParts[5])
	if userSearchCountry == "" && boolVariable == false {
		countryInfo = SearchForAllCountriesCSV(2021, "", w)
	} else if userSearchCountry != "" && boolVariable == false {
		countryInfo = SearchForAllCountriesCSV(2021, userSearchCountry, w)
	} else if boolVariable == true {
		countryInfo = searchForNeighbourCountriesCSV(2021, userSearchCountry, w)
	}
	w.Header().Add("content-type", "application/json")
	err := json.NewEncoder(w).Encode(countryInfo)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when trying to encode countryInfo")
		return
	}
}
