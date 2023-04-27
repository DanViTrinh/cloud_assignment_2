package handlers

import (
	"assignment2/constants"
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"testing"
)

const TEST_ERROR_MARGIN = 0.0000000001

func TestGetRecordsBetweenDates(t *testing.T) {

	case1 := []structs.CountryInfo{{Name: "Norway", Code: "nor", Year: 1970, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1971, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1972, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1973, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1974, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1975, Renewable: float64(0.3)},
	}
	result1 := []structs.CountryInfo{
		{Name: "Norway", Code: "nor", Year: 1972, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1973, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1974, Renewable: float64(0.3)},
	}

	type args struct {
		records *[]structs.CountryInfo
		begin   int
		end     int
	}
	tests := []struct {
		name string
		args args
		want []structs.CountryInfo
	}{
		{
			name: "Testing defaults",
			args: args{
				records: &case1,
				begin:   BEGINNING_DEFAULT,
				end:     END_DEFAULT,
			},
			want: case1,
		},
		{
			name: "Testing with limits",
			args: args{
				records: &case1,
				begin:   1972,
				end:     1974,
			},
			want: result1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := GetRecordsBetweenDates(test.args.records, test.args.begin, test.args.end); !reflect.DeepEqual(got, test.want) {
				t.Errorf("GetRecordsBetweenDates() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestCalculateAverageBetween(t *testing.T) {
	case1 := []structs.CountryInfo{{Name: "Norway", Code: "nor", Year: 1970, Renewable: float64(0.1)},
		{Name: "Norway", Code: "nor", Year: 1971, Renewable: float64(0.2)},
		{Name: "Norway", Code: "nor", Year: 1972, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1975, Renewable: float64(0.6)},
	}

	type args struct {
		country []structs.CountryInfo
		begin   int
		end     int
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{
			name: "Test default",
			args: args{
				country: case1,
				begin:   BEGINNING_DEFAULT,
				end:     END_DEFAULT,
			},
			want: 0.3,
		},
		{
			name: "Test with specified limits",
			args: args{
				country: case1,
				begin:   1971,
				end:     1972,
			},
			want: 0.25,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := CalculateAverageBetween(test.args.country, test.args.begin, test.args.end); got-test.want > TEST_ERROR_MARGIN {
				t.Errorf("CalculateAverageBetween() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestCalculateAverageForEach(t *testing.T) {
	norway := []structs.CountryInfo{{Name: "Norway", Code: "nor", Year: 1970, Renewable: float64(0.0)},
		{Name: "Norway", Code: "nor", Year: 1971, Renewable: float64(0.2)},
		{Name: "Norway", Code: "nor", Year: 1972, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1975, Renewable: float64(0.7)},
	}
	sweden := []structs.CountryInfo{{Name: "Sweden", Code: "swe", Year: 1970, Renewable: float64(0.0)},
		{Name: "Sweden", Code: "swe", Year: 1971, Renewable: float64(0.0)},
		{Name: "Sweden", Code: "swe", Year: 1972, Renewable: float64(0.1)},
		{Name: "Sweden", Code: "swe", Year: 1975, Renewable: float64(0.3)},
	}

	type args struct {
		countries *map[string][]structs.CountryInfo
		begin     int
		end       int
	}
	tests := []struct {
		name string
		args args
		want []structs.CountryInfoAverage
	}{
		{
			name: "Default",
			args: args{
				countries: &map[string][]structs.CountryInfo{"nor": norway, "swe": sweden},
				begin:     BEGINNING_DEFAULT,
				end:       END_DEFAULT,
			},
			want: []structs.CountryInfoAverage{{
				Name:      "Norway",
				Code:      "nor",
				Renewable: 0.3,
			}, {
				Name:      "Sweden",
				Code:      "swe",
				Renewable: 0.1,
			},
			},
		}, {
			name: "With limits",
			args: args{countries: &map[string][]structs.CountryInfo{"nor": norway, "swe": sweden},
				begin: 1972,
				end:   END_DEFAULT},
			want: []structs.CountryInfoAverage{{
				Name:      "Norway",
				Code:      "nor",
				Renewable: 0.5,
			}, {
				Name:      "Sweden",
				Code:      "swe",
				Renewable: 0.2,
			},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			//have to manually sort lists as iterating over maps do not guarantee order
			got := CalculateAverageForEach(tt.args.countries, tt.args.begin, tt.args.end)
			sort.Slice(got, func(i, j int) bool { return got[i].Name < got[j].Name })
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CalculateAverageForEach() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_HistoryRenewablesHandlerForCountries(t *testing.T) {

	countries, err := utils.ReadCSVCountriesGeneric("../Data/renewable-share-energy.csv")
	if err != nil {
		t.Fatal("Loading of data failed", err.Error())
	}
	sweden := countries["SWE"]

	webhooks, err := utils.NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)
	if err != nil {
		t.Fatal(err.Error())
		return
	}
	handler := HistoryRenewablesHandler(webhooks)
	testServer := httptest.NewServer(http.HandlerFunc(handler))

	defer testServer.Close()
	//Construction of all test cases
	tests := []struct {
		name     string
		request  string
		autoSort bool // True if the data is allowed to be unordered. Required because deepEqual is order sensitive
		want     []structs.CountryInfo
	}{{
		name:     "All data for norway",
		request:  testServer.URL + constants.HISTORY_ENDPOINT_PATH + "/nor",
		autoSort: true,
		want:     countries["NOR"],
	},
		{
			name:     "Sweden data 1980-1990",
			request:  testServer.URL + constants.HISTORY_ENDPOINT_PATH + "/swe?begin=1980&end=1990",
			autoSort: true,
			want:     GetRecordsBetweenDates(&sweden, 1980, 1990),
		},
		{
			name:     "All data for norway sortByValue",
			request:  testServer.URL + constants.HISTORY_ENDPOINT_PATH + "/nor?sortByValue=true",
			autoSort: false,
			want:     countries["NOR"],
		},
		{
			name:     "Sweden data 1980-1990 sortByValue",
			request:  testServer.URL + constants.HISTORY_ENDPOINT_PATH + "/swe?begin=1980&end=1990&sortByValue=true",
			autoSort: false,
			want:     GetRecordsBetweenDates(&sweden, 1980, 1990),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := http.Client{}
			resp, err := client.Get(tt.request)

			if err != nil {
				t.Fatal("Get request to URL failed:", err.Error())
			}
			output := make([]structs.CountryInfo, 0)
			err = json.NewDecoder(resp.Body).Decode(&output)
			if err != nil {
				t.Fatal("Get request to URL failed:", err.Error())
			}
			//sort the arrays for equal check
			sort.Slice(tt.want, func(i, j int) bool { return tt.want[i].Renewable < tt.want[j].Renewable })
			//sorts output if it is allowed to be unordered. need for deepEqual check
			if tt.autoSort {
				sort.Slice(output, func(i, j int) bool { return output[i].Renewable < output[j].Renewable })
			}
			if !reflect.DeepEqual(tt.want, output) {
				t.Errorf("historyendpoint = %v,\n want %v", output, tt.want)
			}
		})
	}
}

func TestHistoryRenewablesHandlerForAverage(t *testing.T) {
	countries, err := utils.ReadCSVCountriesGeneric("../Data/renewable-share-energy.csv")

	if err != nil {
		t.Fatal("Loading of data failed", err.Error())
	}
	handler := HistoryRenewablesHandler
	webhooks, err := utils.NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)
	if err != nil {
		t.Fatalf("Failed to initialize webhook manager: %v", err)
	}
	testServer := httptest.NewServer(http.HandlerFunc(handler(webhooks)))
	defer testServer.Close()
	tests := []struct {
		name     string
		request  string
		autoSort bool // True if the data is allowed to be unordered. Required because deepEqual is order sensitive
		want     []structs.CountryInfoAverage
	}{{
		name:     "Average data for all",
		request:  testServer.URL + constants.HISTORY_ENDPOINT_PATH,
		autoSort: true,
		want:     CalculateAverageForEach(&countries, BEGINNING_DEFAULT, END_DEFAULT),
	}, {
		name:     "Sort by value test",
		request:  testServer.URL + constants.HISTORY_ENDPOINT_PATH + "?sortByValue=true",
		autoSort: false,
		want:     CalculateAverageForEach(&countries, BEGINNING_DEFAULT, END_DEFAULT),
	}, {
		name:     "Average for time period",
		request:  testServer.URL + constants.HISTORY_ENDPOINT_PATH + "?begin=1980&end=2000",
		autoSort: true,
		want:     CalculateAverageForEach(&countries, 1980, 2000),
	},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := http.Client{}
			resp, err := client.Get(tt.request)

			if err != nil {
				t.Fatal("Get request to URL failed:", err.Error())
			}
			output := make([]structs.CountryInfoAverage, 0)
			err = json.NewDecoder(resp.Body).Decode(&output)
			if err != nil {
				t.Fatal("Get request to URL failed:", err.Error())
			}
			//if autoSort is enabled. sorts the output based on name in case of countries with 0 renew ability
			if tt.autoSort {
				sort.Slice(tt.want, func(i, j int) bool { return tt.want[i].Name < tt.want[j].Name })
				sort.Slice(output, func(i, j int) bool { return output[i].Name < output[j].Name })
			} else {
				//sort the arrays for equal check based on value instead of name
				sort.Slice(tt.want, func(i, j int) bool { return tt.want[i].Renewable < tt.want[j].Renewable })
			}
			if !reflect.DeepEqual(tt.want, output) {
				t.Errorf("historyendpoint = %v,\n want %v", output, tt.want)
			}
		})
	}

}
