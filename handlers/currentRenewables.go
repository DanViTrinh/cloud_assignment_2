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

func SearchForAllCountries(year int, countryCode string) []structs.CountryInfo {
	countriesCSV, err := utils.ReadCSVCountries()
	if err != nil {
		log.Printf("error of some sort")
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
			}
			if info.Year == year && info.Code == strings.ToUpper(countryCode) {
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

func searchForCountryInAPI(countryISOCode string) []structs.BorderCountry {
	urlCountry := REST_COUNTRIES_PATH_ALPHA + strings.ToUpper(countryISOCode)
	var countryInfoFromAPI []structs.BorderCountry
	get, err := http.Get(urlCountry)
	if err != nil {
		log.Println("Error when calling the restcountries api")
		return nil
	}
	if err := json.NewDecoder(get.Body).Decode(&countryInfoFromAPI); err != nil {
		log.Println("Error when decoding country info into country BorderCountry struct")
		return nil
	}
	return countryInfoFromAPI
}

func searchForBorderingCountriesAPI(countryISOCode string) []structs.BorderCountry {
	countriesInfoFromAPI := searchForCountryInAPI(countryISOCode)
	var borderingCountries []structs.BorderCountry
	var neighbourInfo []structs.BorderCountry
	for _, country := range countriesInfoFromAPI {
		for _, neighbour := range country.Borders {
			urlCountry := REST_COUNTRIES_PATH_ALPHA + neighbour
			get, err := http.Get(urlCountry)
			if err != nil {
				log.Println("Error when calling the restcountries api")
				return nil
			}
			if err := json.NewDecoder(get.Body).Decode(&neighbourInfo); err != nil {
				log.Println("Error when decoding country info into country BorderCountry struct")
				return nil
			}
			borderingCountries = append(borderingCountries, neighbourInfo...)
		}
	}
	return borderingCountries
}

func borderingCountriesInfoCSV(countryISOCode string, year int) []structs.CountryInfo {
	var countryInfoFromCSV []structs.CountryInfo
	countriesCSV, err := utils.ReadCSVCountries()
	if err != nil {
		log.Printf("error of some sort")
		return nil
	}
	neighbourInfoFromAPI := searchForBorderingCountriesAPI(countryISOCode)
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

func searchForNeighbourCountriesCSV(year int, countryCode string) []structs.CountryInfo {
	countries, err := utils.ReadCSVCountries()
	if err != nil {
		log.Printf("error of some sort")
		return nil
	}
	var countryInfoFromCSV []structs.CountryInfo
	for _, countries := range countries {
		for _, info := range countries {
			if info.Code == countryCode {
				countryInfoFromCSV = borderingCountriesInfoCSV(countryCode, year)
			}
		}
	}
	return countryInfoFromCSV
}

func CurrentRenewablesHandlerGet(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		log.Printf("length error")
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
			http.Error(w, "Invalid boolean parameter"+"\n"+"Error code is: "+
				strconv.Itoa(http.StatusBadRequest), http.StatusBadRequest)
			log.Println("Error when trying to convert string to bool")
			return
		}
	}
	userSearchCountryCode := url.QueryEscape(pathParts[5])
	if userSearchCountryCode == "" && booleanVariable == false {
		countryInfo = SearchForAllCountries(2021, "")
	} else if userSearchCountryCode == "" && booleanVariable == true {
		log.Printf("error of some sort")
	} else if userSearchCountryCode != "" && booleanVariable == false {
		countryInfo = SearchForAllCountries(2021, userSearchCountryCode)
	} else if booleanVariable == true {
		countryInfo = searchForNeighbourCountriesCSV(2021, userSearchCountryCode)
	}
	w.Header().Add("content-type", "application/json")
	err := json.NewEncoder(w).Encode(countryInfo)
	if err != nil {
		return
	}
}
