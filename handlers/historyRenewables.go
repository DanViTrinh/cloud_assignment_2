package handlers

import (
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
)

func HistoryRenewablesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		histHandlerGet(w, r)
	default:
		fmt.Println("No implementation for method " + r.Method)
		http.Error(w, http.StatusText(http.StatusNotImplemented),
			http.StatusNotImplemented)
	}
}

func histHandlerGet(w http.ResponseWriter, r *http.Request) {
	urlinfo := strings.Split(strings.TrimSuffix(r.URL.Path, "/"), "/")
	countrystr := ""
	//checks if a country is specified on the path
	if len(urlinfo) == 6 {
		countrystr = strings.ToUpper(strings.Replace(urlinfo[5], "%20", " ", -1))
	}
	//gets year specifiers
	begin := -1
	end := math.MaxInt
	if i, err := strconv.Atoi(r.URL.Query().Get("begin")); err == nil {
		begin = i
	}
	if i, err := strconv.Atoi(r.URL.Query().Get("end")); err == nil {
		end = i
	}

	//loads the datasett.
	countiresData, err := utils.ReadCSVCountries()
	if err != nil {
		log.Println(err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError)
	}
	//make array for output data
	output := make([]structs.CountryInfo, 0)
	if countrystr != "" {
		output = countiresData[countrystr]
	} else {
		output = utils.UnwarpMap(&countiresData)
	}
	//filters for years if they have been specified.
	if begin != -1 || end != math.MaxInt {
		output = getRecordsBetweenDates(&output, begin, end)
	}
	w.Header().Set("content-type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "	")
	err = enc.Encode(output)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
}

//getRecordsBetweenDates takes an array of CountryInfo structs and returns a
// new array that has been filtered for years between begin and end
func getRecordsBetweenDates(records *[]structs.CountryInfo, begin, end int) []structs.CountryInfo {

	output := make([]structs.CountryInfo, 0)
	for _, record := range *records {
		if begin <= record.Year && record.Year <= end {
			output = append(output, record)
		}
	}
	return output
}
