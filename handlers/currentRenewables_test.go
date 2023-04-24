package handlers

import (
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestCurrentRenewablesHandler(t *testing.T) {
	caseNor := []structs.CountryInfo{
		{Name: "Norway", Code: "NOR", Year: 2021, Renewable: float64(71.55836486816406)},
		{Name: "Finland", Code: "FIN", Year: 2021, Renewable: float64(34.611289978027344)},
		{Name: "Sweden", Code: "SWE", Year: 2021, Renewable: float64(50.924007415771484)},
		{Name: "Russia", Code: "RUS", Year: 2021, Renewable: float64(6.620289325714111)},
	}
	norwayOnly := []structs.CountryInfo{
		{Name: "Norway", Code: "NOR", Year: 2021, Renewable: float64(71.55836486816406)},
	}
	handler := CurrentRenewablesHandler
	server := httptest.NewServer(http.HandlerFunc(handler(borderingCountriesNorway())))
	defer server.Close()

	client := http.Client{}

	type args struct {
		url string
	}

	tests := []struct {
		name string
		args args
		want []structs.CountryInfo
	}{
		{
			name: "Testing Norway's neighbours",
			args: args{
				server.URL + "/energy/v1/renewables/current/nor?neighbours=true",
			},
			want: caseNor,
		}, {
			name: "Testing Norway",
			args: args{
				server.URL + "/energy/v1/renewables/current/nor",
			},
			want: norwayOnly,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := client.Get(tt.args.url)
			if err != nil {
				t.Fatal("Get request to URL failed:", err.Error())
			} else if resp.StatusCode != http.StatusOK {
				t.Fatal("Status code from client.Get() is not 200. Status code is: ", resp.StatusCode)
			}
			countryInfo := []structs.CountryInfo{}
			err = json.NewDecoder(resp.Body).Decode(&countryInfo)
			if err != nil {
				t.Fatal("Decode body into borderingCountries struct failed:", err.Error())
			}
			if !reflect.DeepEqual(countryInfo, tt.want) {
				t.Errorf("borderingCountriesInfoCSV() = %v, want %v", countryInfo, tt.want)
			}
		})
	}
}

/*
func TestCurrentRenewablesHandlerGet(t *testing.T) {
	type args struct {
		w       http.ResponseWriter
		r       *http.Request
		httpGet HttpGetFunc
	}
	tests := []struct {
		name string
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			CurrentRenewablesHandlerGet(tt.args.w, tt.args.r, tt.args.httpGet)
		})
	}
}
*/

func TestSearchForAllCountriesCSV(t *testing.T) {
	caseNor := []structs.CountryInfo{
		{Name: "Norway", Code: "NOR", Year: 2021, Renewable: float64(71.55836486816406)},
	}
	type args struct {
		year    int
		country string
	}
	tests := []struct {
		name string
		args args
		want []structs.CountryInfo
	}{
		{
			name: "Testing Norway with code",
			args: args{
				year:    2021,
				country: "nor",
			},
			want: caseNor,
		},
		{
			name: "Testing Norway with name",
			args: args{
				year:    2021,
				country: "Norway",
			},
			want: caseNor,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SearchForAllCountriesCSV(test.args.year, test.args.country); !reflect.DeepEqual(got, test.want) {
				t.Errorf("SearchForAllCountriesCSV() = %v, want %v", got, test.want)
			}
		})
	}
}

func borderingCountriesNorway() func(url string) (*http.Response, error) {
	borderingCountryInfoStruct := []structs.BorderCountry{
		{Name: structs.Name{Name: "Norway"}, Borders: []string{"FIN", "SWE", "RUS"}, Isocode: "NOR"},
		{Name: structs.Name{Name: "Finland"}, Borders: []string{"NOR", "SWE", "RUS"}, Isocode: "FIN"},
		{Name: structs.Name{Name: "Sweden"}, Borders: []string{"FIN", "NOR"}, Isocode: "SWE"},
		{Name: structs.Name{Name: "Russia"}, Borders: []string{"AZE", "BLR", "CHN", "EST", "FIN", "GEO", "KAZ", "PRK", "LVA", "LTU", "MNG", "NOR", "POL", "UKR"}, Isocode: "RUS"},
	}
	return utils.StubRestCountriesGet(borderingCountryInfoStruct)

	//return utils.StubRestCountriesGet(borderingCountryInfoStruct)
}

func Test_borderingCountriesInfoCSV(t *testing.T) {
	caseNor := []structs.CountryInfo{
		{Name: "Norway", Code: "NOR", Year: 2021, Renewable: float64(71.55836486816406)},
		{Name: "Finland", Code: "FIN", Year: 2021, Renewable: float64(34.611289978027344)},
		{Name: "Sweden", Code: "SWE", Year: 2021, Renewable: float64(50.924007415771484)},
		{Name: "Russia", Code: "RUS", Year: 2021, Renewable: float64(6.620289325714111)},
	}
	//var respWriter http.ResponseWriter
	type args struct {
		country string
		year    int
		w       http.ResponseWriter
		httpGet HttpGetFunc
	}
	tests := []struct {
		name string
		args args
		want []structs.CountryInfo
	}{
		{
			name: "Testing Norway with code",
			args: args{
				year:    2021,
				country: "NOR",
				//w:       respWriter,
				httpGet: borderingCountriesNorway(),
			},
			want: caseNor,
		}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := borderingCountriesInfoCSV(tt.args.country, tt.args.year, tt.args.w, tt.args.httpGet); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("borderingCountriesInfoCSV() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_findMax(t *testing.T) {
	tests := []struct {
		name    string
		want    int
		wantErr bool
	}{
		{
			name: "Getting max year",
			want: 2021,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := findMax()
			if (err != nil) != tt.wantErr {
				t.Errorf("findMax() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("findMax() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_getBoolQueryParam(t *testing.T) {
	type args struct {
		r         *http.Request
		paramName string
	}
	tests := []struct {
		name    string
		args    args
		want    bool
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getBoolQueryParam(tt.args.r, tt.args.paramName)
			if (err != nil) != tt.wantErr {
				t.Errorf("getBoolQueryParam() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("getBoolQueryParam() got = %v, want %v", got, tt.want)
			}
		})
	}
}

/**
func Test_searchForBorderingCountriesAPI(t *testing.T) {
	type args struct {
		country string
		w       http.ResponseWriter
		httpGet HttpGetFunc
	}
	tests := []struct {
		name string
		args args
		want []structs.BorderCountry
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := searchForBorderingCountriesAPI(tt.args.country, tt.args.w, tt.args.httpGet); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("searchForBorderingCountriesAPI() = %v, want %v", got, tt.want)
			}
		})
	}
}

*/

func Test_searchForCountryAPI(t *testing.T) {
	case1 := []structs.BorderCountry{
		{
			Name:    structs.Name{Name: "Norway"},
			Borders: []string{"FIN", "SWE", "RUS"},
			Isocode: "NO",
		},
	}
	mockHttpGet := utils.StubRestCountriesGet(case1)
	w := httptest.NewRecorder()
	handler := CurrentRenewablesHandler(utils.StubRestCountriesGet(case1))
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()
	type args struct {
		country string
		request string
		w       http.ResponseWriter
		httpGet HttpGetFunc
	}
	tests := []struct {
		name    string
		request string
		args    args
		want    []structs.BorderCountry
	}{
		{
			name: "Test search for country by name",
			args: args{
				country: "Norway",
				request: server.URL + REST_COUNTRIES_PATH_NAME + "Norway",
				w:       w,
				httpGet: mockHttpGet,
			},
			want: case1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := searchForCountryAPI(tt.args.country, tt.args.w, tt.args.httpGet); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("searchForCountryAPI() = %v, want %v", got, tt.want)
			}
		})
	}
}
