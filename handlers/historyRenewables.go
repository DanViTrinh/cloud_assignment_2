package handlers

import (
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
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

	w.Header().Set("content-type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "	")
	err = enc.Encode(output)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
}
