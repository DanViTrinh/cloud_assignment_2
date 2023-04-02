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
	countries, err := utils.ReadCSVCountries()
	if err != nil {
		log.Printf("error of some sort")
		return nil
	}
	var countryInfo []structs.CountryInfo
	for _, countries := range countries {
		for _, info := range countries {
			if info.Year == year && countryCode == "" {
				info := structs.CountryInfo{
					Name:      info.Name,
					Code:      info.Code,
					Year:      info.Year,
					Renewable: info.Renewable,
				}
				countryInfo = append(countryInfo, info)
			}
			if info.Year == year && info.Code == strings.ToUpper(countryCode) {
				info := structs.CountryInfo{
					Name:      info.Name,
					Code:      info.Code,
					Year:      info.Year,
					Renewable: info.Renewable,
				}
				countryInfo = append(countryInfo, info)
			}
		}
	}
	return countryInfo
}

func searchForNeighbourCountries(year int, countryCode string) []structs.CountryInfo {
	countries, err := utils.ReadCSVCountries()
	if err != nil {
		log.Printf("error of some sort")
		return nil
	}
	var countryInfo []structs.CountryInfo
	for _, countries := range countries {
		for _, info := range countries {
			if info.Code == countryCode {
				info := structs.CountryInfo{
					//Search in restcountries API
				}
				countryInfo = append(countryInfo, info)
			}
		}
	}
	return nil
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
		countryInfo = searchForNeighbourCountries(2021, userSearchCountryCode)
	}
	w.Header().Add("content-type", "application/json")
	err := json.NewEncoder(w).Encode(countryInfo)
	if err != nil {
		return
	}
}
