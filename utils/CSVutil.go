package utils

import (
	"assignment2/handlers"
	"encoding/csv"
	"os"
	"strconv"
)

// ReadCSVCountries function to read the csv file and returns a map between
//country codes and a list of entries for energy
func ReadCSVCountries() (map[string][]handlers.CountryInfo, error) {
	file, err := os.Open("Data/renewable-share-energy.csv")
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
		}
	}(file)
	reader := csv.NewReader(file)
	//todo this loops one too many times.
	values, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	values = values[1:]
	countries := make(map[string][]handlers.CountryInfo)
	for _, value := range values {
		code := value[1]
		if code != "" {
			name := value[0]
			year, err := strconv.Atoi(value[2])
			if err != nil {
				return nil, err
			}
			renewable, err := strconv.ParseFloat(value[3], 32)
			if err != nil {
				return nil, err
			}
			//check if country is not in map
			if _, ok := countries[code]; ok == false {
				countries[code] = []handlers.CountryInfo{{Name: name, Code: code,
					Year: year, Renewable: renewable}}
			} else {
				entries, _ := countries[code]
				entries = append(entries,
					handlers.CountryInfo{Name: name, Code: code, Year: year, Renewable: renewable})
				countries[code] = entries
			}
		}
	}
	return countries, nil
}
