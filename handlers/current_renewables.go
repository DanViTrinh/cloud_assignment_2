package handlers

import (
	"assignment2/structs"
	"assignment2/utils"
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

func SearchForAllCountries(year int) []structs.CountryInfo {
	countries, err := utils.ReadCSVCountries()
	if err != nil {
		log.Printf("error of some sort")
		return nil
	}
	var countryInfo []structs.CountryInfo
	for _, countries := range countries {
		for _, info := range countries {
			if info.Year == year {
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

func searchForAllNeighbours() {

}

func CurrentRenewablesHandlerGet(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		log.Printf("length error")
		return
	}
	userSearchCountryCode := url.QueryEscape(pathParts[6])
	if userSearchCountryCode == "" {
		SearchForAllCountries(2021)
	}
	queryValues := r.URL.Query()
	neighbourBoolVariable := queryValues.Get("neighbours")
	if neighbourBoolVariable == "" {
		// do something if the neighbours parameter is not present
	} else {
		booleanVariable, err := strconv.ParseBool(neighbourBoolVariable)
		if err != nil {
			http.Error(w, "Invalid boolean parameter"+"\n"+"Error code is: "+
				strconv.Itoa(http.StatusBadRequest), http.StatusBadRequest)
			log.Println("Error when trying to convert string to bool")
			return
		}
		if booleanVariable == true {
			// do something if booleanVariable is true
		} else {
			// do something else if booleanVariable is false
		}
	}
}
