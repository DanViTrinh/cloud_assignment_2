package handlers

import (
	"assignment2/constants"
	"assignment2/structs"
	"assignment2/utils"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func Test_Status(t *testing.T) {
	status := structs.Status{
		Countries_api:   http.StatusOK,
		Notification_db: http.StatusOK,
		Webhooks:        5,
		Version:         "V1",
		Uptime:          10.0,
	}

	webhooks, err := utils.NewWebhookManager("../"+constants.FIRESTORE_AUTHENTICATION_PATH, constants.TEST_COLLECTION_NAME)
	if err != nil {
		t.Fatal("Error using webhook manager.")
	}
	if err != nil {
		t.Fatal("Error using webhook manager.")
	}

	type args struct {
		countryAPIStatus func(url string) (*http.Response, error)
		notificationDB   func() int
		time             func() float64
		numberOfWebhooks func() int
		versionNumber    func() string
	}

	tests := []struct {
		name string
		args args
		want structs.Status
	}{
		{
			name: "Testing status",
			args: args{
				countryAPIStatus: server(http.StatusOK),
				notificationDB:   notificationDB(webhooks),
				time:             getTime(10.0),
				numberOfWebhooks: getNumberOfWebhooks(5),
				versionNumber:    getVersionNumber("V1"),
			},
			want: status,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testServer := httptest.NewServer(http.HandlerFunc(StatusHandler(
				tt.args.countryAPIStatus, tt.args.time, tt.args.numberOfWebhooks, tt.args.versionNumber, webhooks)))

			defer testServer.Close()

			client := http.Client{}

			resp, err := client.Get(testServer.URL)

			if err != nil {
				t.Fatal("Get request to URL failed:", err.Error())
			}

			statusStruct := structs.Status{}
			err = json.NewDecoder(resp.Body).Decode(&statusStruct)

			if err != nil {
				t.Fatalf("failed to decode response into statusStruct: %v", err)
			}

			if !reflect.DeepEqual(statusStruct, tt.want) {
				t.Errorf("StatusHandler() = %v, want %v", statusStruct, tt.want)
			}
		})
	}
}

// servers
// Test cases for status codes that the servers can return
func server(statusCode int) func(url string) (*http.Response, error) {
	countriesApiStatusCode := statusCode

	return func(url string) (*http.Response, error) {
		buf := new(bytes.Buffer)
		resp, err := stubResponseForCountryAPI(buf, url, countriesApiStatusCode)
		return resp, err
	}
}

func notificationDB(webhooks utils.WebhookManager) func() int {
	return func() int {
		return utils.WebhookManager.Status(webhooks)
	}
}

// compareUrl
// Compares url to find out which endpoint to send status code for
func stubResponseForCountryAPI(buf *bytes.Buffer, url string,
	countriesApiStatusCode int) (*http.Response, error) {
	var resp *http.Response
	var err error
	if strings.Compare(url, constants.REST_COUNTRIES_PATH) == 0 {
		/*Converts the content of countriesApiStatusCode
		to its binary representation*/
		err = binary.Write(buf, binary.LittleEndian, countriesApiStatusCode)
		if err == nil {
			log.Println("Error when writing to the byte buffer during testing.")
			resp = nil
			err = nil
			return resp, err
		}
	}
	return getResp(buf), nil
}

// getResp
// Returns a http response based on the content of the parameter
func getResp(body io.Reader) *http.Response {
	return &http.Response{
		StatusCode: 200,
		Body:       ioutil.NopCloser(body),
	}
}

// getTime
// Test cases for upTime
func getTime(upTime float64) func() float64 {
	return func() float64 {
		return upTime
	}
}

// getNumberOfWebhooks
// Test cases for number of webhooks
func getNumberOfWebhooks(numberOfWebhooks int) func() int {
	return func() int {
		return numberOfWebhooks
	}
}

// getVersionNumber
// Test cases for version numbers
func getVersionNumber(versionNumber string) func() string {
	return func() string {
		return versionNumber
	}
}
