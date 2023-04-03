package handlers

import (
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"fmt"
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
		fmt.Println("No implementation for method " + r.Method)
		http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
	}
}

func SearchForAllCountries(year int, countryCode string, w http.ResponseWriter) []structs.CountryInfo {
	countriesCSV, err := utils.ReadCSVCountries()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when reading CSV file")
		return nil
	}
	var countryInfoFromCSV []structs.CountryInfo
	for _, countries := range countriesCSV {
		for _, info := range countries {
			if info.Year == year && countryCode == "" {
				info := structs.CountryInfo{
					Name:      info.Name,
					Code:      info.Code,
					Year:      info.Year,
					Renewable: info.Renewable,
				}
				countryInfoFromCSV = append(countryInfoFromCSV, info)
			} else if info.Year == year && info.Code == countryCode {
				info := structs.CountryInfo{
					Name:      info.Name,
					Code:      info.Code,
					Year:      info.Year,
					Renewable: info.Renewable,
				}
				countryInfoFromCSV = append(countryInfoFromCSV, info)
			}
		}
	}
	return countryInfoFromCSV
}

func searchForCountryInAPI(countryISOCode string, w http.ResponseWriter) []structs.BorderCountry {
	urlCountry := REST_COUNTRIES_PATH_ALPHA + countryISOCode
	var countryInfoFromAPI []structs.BorderCountry
	get, err := http.Get(urlCountry)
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

func searchForBorderingCountriesAPI(countryISOCode string, w http.ResponseWriter) []structs.BorderCountry {
	countriesInfoFromAPI := searchForCountryInAPI(countryISOCode, w)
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

func borderingCountriesInfoCSV(countryISOCode string, year int, w http.ResponseWriter) []structs.CountryInfo {
	var countryInfoFromCSV []structs.CountryInfo
	countriesCSV, err := utils.ReadCSVCountries()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when reading CSV file")
		return nil
	}
	neighbourInfoFromAPI := searchForBorderingCountriesAPI(countryISOCode, w)
	for _, country := range neighbourInfoFromAPI {
		for _, countries := range countriesCSV {
			for _, info := range countries {
				if country.Name.Name == info.Name && year == info.Year {
					infoOfCountry := structs.CountryInfo{
						Name:      info.Name,
						Code:      info.Code,
						Year:      info.Year,
						Renewable: info.Renewable,
					}
					countryInfoFromCSV = append(countryInfoFromCSV, infoOfCountry)
				}
			}
		}
	}
	return countryInfoFromCSV
}

func searchForNeighbourCountriesCSV(year int, countryCode string, w http.ResponseWriter) []structs.CountryInfo {
	countries, err := utils.ReadCSVCountries()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Printf("Error when reading CSV file")
		return nil
	}
	var countryInfoFromCSV []structs.CountryInfo
	for _, countries := range countries {
		for _, info := range countries {
			if info.Code == countryCode {
				countryInfoFromCSV = borderingCountriesInfoCSV(countryCode, year, w)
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
		http.Error(w, "Invalid formatting. Format must be: "+
			"energy/v1/renewables/current/{name or code of country}\n"+
			"You can also add ?neighbours=true after the name/code to see stats"+
			" of the neighbouring countries", http.StatusBadRequest)
		log.Println("Format error, invalid length of request")
		return
	}
	var countryInfo []structs.CountryInfo
	queryValues := r.URL.Query()
	neighbourBoolVariable := queryValues.Get("neighbours")
	booleanVariable := false
	if neighbourBoolVariable != "" {
		var err error
		booleanVariable, err = strconv.ParseBool(neighbourBoolVariable)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			log.Println("Error when trying to convert string to bool")
			return
		}
	}
	userSearchCountryCode := strings.ToUpper(url.QueryEscape(pathParts[5]))
	if userSearchCountryCode == "" && booleanVariable == false {
		countryInfo = SearchForAllCountries(2021, "", w)
	} else if userSearchCountryCode != "" && booleanVariable == false {
		countryInfo = SearchForAllCountries(2021, userSearchCountryCode, w)
	} else if booleanVariable == true {
		countryInfo = searchForNeighbourCountriesCSV(2021, userSearchCountryCode, w)
	} else if userSearchCountryCode == "" && booleanVariable == true {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		log.Println("Formatting error, cannot search for neighbour with no country specified")
		return
	}
	w.Header().Add("content-type", "application/json")
	err := json.NewEncoder(w).Encode(countryInfo)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		log.Println("Error when trying to encode countryInfo")
		return
	}
}
