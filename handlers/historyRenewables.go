package handlers

import (
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

const BEGINNING_DEFAULT = -1
const END_DEFAULT = math.MaxInt

func HistoryRenewablesHandler(webhooks utils.WebhookManager) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			webhooks.InvokeEndpointEvent()
			histHandlerGet(w, r, webhooks)
		default:
			log.Println("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented),
				http.StatusNotImplemented)
		}
	}
}

//TODO maybe make queries case insensitive
func histHandlerGet(w http.ResponseWriter, r *http.Request, webhooks utils.WebhookManager) {
	urlInfo := strings.Split(strings.TrimSuffix(r.URL.Path, "/"), "/")
	countryStr := ""
	//checks if a country is specified on the path
	if len(urlInfo) == 6 {
		countryStr = strings.ToUpper(strings.Replace(urlInfo[5], "%20", " ", -1))
	}
	//gets year specifiers
	begin := BEGINNING_DEFAULT
	end := END_DEFAULT
	if i, err := strconv.Atoi(r.URL.Query().Get("begin")); err == nil {
		begin = i
	}
	if i, err := strconv.Atoi(r.URL.Query().Get("end")); err == nil {
		end = i
	}
	//Checks if user wants output sorted.
	sortbyValue := false
	if i, err := strconv.ParseBool(r.URL.Query().Get("sortByValue")); err == nil {
		sortbyValue = i
	}

	//loads the dataset.
	countriesData, err := utils.ReadCSVCountries()
	if err != nil {
		log.Println(err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError)
	}
	//make array for output data
	output := make([]structs.RRecord, 0)
	//if a specific country is specified else give average for all countries
	if countryStr != "" {
		tmp := countriesData[countryStr]
		//filters for any date specifiers.
		tmp = GetRecordsBetweenDates(&tmp, begin, end)

		//TODO CHECK IF ERROR HANDLING OF THIS IS NECESSARY
		go webhooks.InvokeCountryEvent(countryStr)
		//Put output into output array
		for _, v := range tmp {
			output = append(output, v)
		}
	} else {
		//TODO maybe add invocations for all countries here or something idk
		for _, v := range CalculateAverageForEach(&countriesData, begin, end) {
			output = append(output, v)
		}
	}
	//sorts list if specified
	if sortbyValue {
		sortByValue(&output)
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

func sortByValue(records *[]structs.RRecord) {
	sort.Slice(*records, func(i, j int) bool { return (*records)[i].GetRenewable() < (*records)[j].GetRenewable() })
}

// GetRecordsBetweenDates takes an array of CountryInfo structs and returns a
// new array that has been filtered for years between begin and end.
// If END_DEFAULT and BEGINNING_DEFAULT are passed it returns the full list again
func GetRecordsBetweenDates(records *[]structs.CountryInfo, begin, end int) []structs.CountryInfo {
	output := make([]structs.CountryInfo, 0)
	if begin == BEGINNING_DEFAULT && end == END_DEFAULT {
		return *records
	}

	for _, record := range *records {
		if begin <= record.Year && record.Year <= end {
			output = append(output, record)
		}
	}
	return output
}

//TODO Decide if returning zero or nothing when the country has no record for the timeslice

// CalculateAverageForEach takes a map of countries and returns a list of countries
// with their average renewable scores over a time slice.
func CalculateAverageForEach(countries *map[string][]structs.CountryInfo, begin, end int) []structs.CountryInfoAverage {
	output := make([]structs.CountryInfoAverage, 0)
	for _, v := range *countries {
		output = append(output, structs.CountryInfoAverage{
			Name:      v[0].Name,
			Code:      v[0].Code,
			Renewable: CalculateAverageBetween(v, begin, end),
		})
	}
	return output
}

// CalculateAverageBetween calculates the average renewable energy for a country
// over a period of time, The period of time is sliced via GetRecordsBetweenDates
func CalculateAverageBetween(country []structs.CountryInfo, begin, end int) float64 {
	average := float64(0)
	//filters for date if it has been specified
	country = GetRecordsBetweenDates(&country, begin, end)
	for _, v := range country {
		average += v.Renewable
	}
	if len(country) == 0 {
		return 0
	}
	return average / float64(len(country))
}
