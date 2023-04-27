package utils

import (
	"assignment2/structs"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
)

const DEFAULT_CSV_PATH = "Data/renewable-share-energy.csv"
const DEFAULT_CSV_PATH2 = "../Data/renewable-share-energy.csv"

// ReadCSVCountries function to read the csv file and returns a map between
// country codes and a list of entries for energy
func ReadCSVCountries() (map[string][]structs.CountryInfo, error) {
	//Test for paths to ensure reliability
	var path string
	if _, err := os.Stat(DEFAULT_CSV_PATH); err == nil {
		path = DEFAULT_CSV_PATH
	} else {
		path = DEFAULT_CSV_PATH2
	}
	return ReadCSVCountriesGeneric(path)
}

//ReadCSVCountriesGeneric reads a csv file of renewable countries from a given path
func ReadCSVCountriesGeneric(path string) (map[string][]structs.CountryInfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Println("error closing file ", err)
		}
	}(file)
	reader := csv.NewReader(file)
	values, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	values = values[1:]
	countries := make(map[string][]structs.CountryInfo)
	for _, value := range values {
		code := value[1]
		if code != "" {
			name := value[0]
			year, err := strconv.Atoi(value[2])
			if err != nil {
				return nil, fmt.Errorf("error parsing year to int: %v", err)
			}
			renewable, err := strconv.ParseFloat(value[3], 64)
			if err != nil {
				return nil, fmt.Errorf("error parsing renewable to float %v", err)
			}
			//check if country is not in map
			if _, ok := countries[code]; ok == false {
				countries[code] = []structs.CountryInfo{{Name: name, Code: code,
					Year: year, Renewable: renewable}}
			} else {
				entries, _ := countries[code]
				entries = append(entries,
					structs.CountryInfo{Name: name, Code: code, Year: year, Renewable: renewable})
				countries[code] = entries
			}
		}
	}
	return countries, nil
}

//UnwrapMap
//takes a map of CountryInfo structs and converts it into an array
func UnwrapMap(countries *map[string][]structs.CountryInfo) []structs.CountryInfo {
	output := make([]structs.CountryInfo, 0)
	for _, country := range *countries {
		for _, record := range country {
			output = append(output, record)
		}
	}
	return output
}

// UnwrapCSVData
// Unwraps the data from the CSV file into a countryInfo struct.
func UnwrapCSVData() ([]structs.CountryInfo, error) {
	countriesCSV, err := ReadCSVCountries()
	if err != nil {
		return nil, err
	}
	unwrap := UnwrapMap(&countriesCSV)
	return unwrap, nil
}
