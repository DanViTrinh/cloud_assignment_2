package handlers

import (
	"assignment2/structs"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

//testCases
//Calls the tests based on case number
func testCases(cases int) (func(url string) (*http.Response, error), func() float64,
	func() int, func() string) {
	//Add different test cases here:
	switch cases {
	case 1:
		mockHTTPGetServer := servers(cases)
		mockGetTime := getTime(cases)
		getNumberOfWebhooks := getNumberOfWebhooks(cases)
		getVersionNumber := getVersionNumber(cases)
		return mockHTTPGetServer, mockGetTime, getNumberOfWebhooks, getVersionNumber
	default:
		log.Println("No implementation for this case: ", cases)
		return nil, nil, nil, nil
	}
}

//servers
//Test cases for status codes that the servers can return
func servers(cases int) func(url string) (*http.Response, error) {
	countriesApiStatusCode := 0
	notificationDbStatusCode := 0
	//Test case 1
	if cases == 1 {
		countriesApiStatusCode = http.StatusOK
		notificationDbStatusCode = http.StatusOK
	}

	return func(url string) (*http.Response, error) {
		buf := new(bytes.Buffer)
		resp, err := compareUrl(buf, url, countriesApiStatusCode, notificationDbStatusCode)
		return resp, err
	}
}

//compareUrl
//Compares url to find out which endpoint to send status code for
func compareUrl(buf *bytes.Buffer, url string,
	countriesApiStatusCode, notificationDbStatusCode int) (*http.Response, error) {
	var resp *http.Response
	var err error
	if strings.Compare(url, REST_COUNTRIES_PATH) == 0 {
		/*Converts the content of countriesApiStatusCode
		to its binary representation*/
		err = binary.Write(buf, binary.LittleEndian, countriesApiStatusCode)
		if err == nil {
			log.Println("Error when writing to the byte buffer during testing.")
			resp = nil
			err = nil
			return resp, err
		}
	} else if strings.Compare(url, "PATH_TO_FIRESTORE") == 0 {
		/*Converts the content of notificationDbStatusCode
		to its binary representation*/
		err = binary.Write(buf, binary.LittleEndian, notificationDbStatusCode)
		if err == nil {
			log.Println("Error when writing to the byte buffer during testing.")
			resp = nil
			err = nil
			return resp, err
		}
	}
	return getResp(buf), nil
}

//getResp
//Returns a http response based on the content of the parameter
func getResp(body io.Reader) *http.Response {
	return &http.Response{
		StatusCode: 200,
		Body:       ioutil.NopCloser(body),
	}
}

//getTime
//Test cases for upTime
func getTime(cases int) func() float64 {
	upTime := -1.0
	if cases == 1 {
		upTime = 30.0
	}
	return func() float64 {
		return upTime
	}
}

//getNumberOfWebhooks
//Test cases for number of webhooks
func getNumberOfWebhooks(cases int) func() int {
	numberOfWebhooks := -1
	if cases == 1 {
		numberOfWebhooks = 6
	}
	return func() int {
		return numberOfWebhooks
	}
}

//getVersionNumber
//Test cases for version numbers
func getVersionNumber(cases int) func() string {
	versionNumber := ""
	if cases == 1 {
		versionNumber = "V1"
	}
	return func() string {
		return versionNumber
	}
}

//TestHttpGetStatus
//Testing the Status service
func TestHttpGetStatus(t *testing.T) {
	case1 := 1
	mockHTTPGetServer, mockGetTime, getNumberOfWebhooks, getVersionNumber := testCases(case1)

	server := httptest.NewServer(http.HandlerFunc(StatusHandler(
		mockHTTPGetServer, mockGetTime, getNumberOfWebhooks, getVersionNumber)))

	defer server.Close()

	client := http.Client{}

	resp, err := client.Get(server.URL)

	if err != nil {
		t.Fatal("Get request to URL failed:", err.Error())
	}

	status := structs.Status{}
	err = json.NewDecoder(resp.Body).Decode(&status)

	if err != nil {
		t.Fatal("Error during decoding:", err.Error())
	}

	if status.Countries_api != http.StatusOK || strings.Compare(status.Version, "V1") != 0 ||
		status.Notification_db != http.StatusOK || status.Webhooks != 6 || status.Uptime != 30.0 {
		t.Fatal("Status information is wrong.")
	}
}
