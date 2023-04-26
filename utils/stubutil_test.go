package utils

import (
	"assignment2/constants"
	"assignment2/structs"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"reflect"
	"testing"
)

func TestArrayToHttpResp(t *testing.T) {
	type args struct {
		data       interface{}
		statusCode int
	}
	case1 := args{
		data: structs.CountryInfo{
			Name:      "Test",
			Code:      "TES",
			Year:      1,
			Renewable: 0,
		},
		statusCode: 200,
	}
	buff := new(bytes.Buffer)
	err := json.NewEncoder(buff).Encode(case1.data)
	if err != nil {
		t.Fatal(err.Error())
	}
	tests := []struct {
		name    string
		args    args
		want    *http.Response
		wantErr bool
	}{
		{name: "Default case",
			args: case1,
			want: &http.Response{
				StatusCode: 200,
				Header:     map[string][]string{"content-type": {"application/json"}},
				Body:       io.NopCloser(buff),
			}, wantErr: false},
		{name: "Test invalid input", args: struct {
			data       interface{}
			statusCode int
		}{data: math.Inf(1), statusCode: 500}, want: nil, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ArrayToHttpResp(tt.args.data, tt.args.statusCode)
			if (err != nil) != tt.wantErr {
				t.Errorf("ArrayToHttpResp() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ArrayToHttpResp() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStubRestCountriesGet(t *testing.T) {
	data := []structs.BorderCountry{
		{Name: structs.Name{Name: "Norway"}, Borders: []string{"FIN", "SWE"}, Isocode: "NOR"},
		{Name: structs.Name{Name: "Finland"}, Borders: []string{"NOR", "SWE"}, Isocode: "FIN"},
		{Name: structs.Name{Name: "Sweden"}, Borders: []string{"FIN", "NOR"}, Isocode: "SWE"},
	}
	type args struct {
		data []structs.BorderCountry
		url  string
	}
	buff := new(bytes.Buffer)
	err := json.NewEncoder(buff).Encode([]structs.BorderCountry{data[0]})
	if err != nil {
		t.Fatal(err.Error())
	}

	type wants struct {
		response *http.Response
		error    error
	}
	tests := []struct {
		name    string
		args    args
		want    wants
		wantErr bool
	}{
		{name: "Test alpha 3", args: struct {
			data []structs.BorderCountry
			url  string
		}{data: data, url: constants.REST_COUNTRIES_PATH_ALPHA + "NOR"},
			want: struct {
				response *http.Response
				error    error
			}{response: &http.Response{
				StatusCode: 200,
				Header:     map[string][]string{"content-type": {"application/json"}},
				Body:       io.NopCloser(buff),
			}, error: nil}, wantErr: false},

		{name: "Test non-existing country", args: struct {
			data []structs.BorderCountry
			url  string
		}{data: data, url: constants.REST_COUNTRIES_PATH_ALPHA + "ASD"}, want: struct {
			response *http.Response
			error    error
		}{response: nil, error: errors.New("NOTHING FOUND")}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := StubRestCountriesGet(tt.args.data)(tt.args.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ArrayToHttpResp() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want.response) {
				t.Errorf("ArrayToHttpResp() got = %v, want %v", got, tt.want.response)
			}
		})
	}
}
