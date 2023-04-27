package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDefaultHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(DefaultHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expectedOutput :=
		`<html>
<head>
	<title>PROG2005 Cloud Technologies - Spring 2023 - Assignment 2</title>
</head>
<body>
	<h1>This is the second assignment in the spring semester 2023 PROG2005 cloud technologies subject</h1>

	<p>To see information of a country's current renewable energy percentage (2021): /energy/v1/renewables/current/{country code or country name?}.</p>
	<p>Example request: <a href="/energy/v1/renewables/current/nor">/energy/v1/renewables/current/nor</a></p>

	<p>To see information of the country and its neighbours as well: /energy/v1/renewables/current/{country code or country name?}?neighbours=true</p>
	<p>Example request: <a href="/energy/v1/renewables/current/norway?neighbours=true">/energy/v1/renewables/current/norway?neighbours=true</a></p>

	<p>To see information of a country's historic renewable energy percentage: /energy/v1/renewables/history/{country code?}</p>
	<p>Example request: <a href="/energy/v1/renewables/history/nor">/energy/v1/renewables/history/nor</a></p>

	<p>To see information of a country's historic renewable energy percentage from one year to another: /energy/v1/renewables/history/{country code?}{?begin=year&end=year?}</p>
	<p>Example request: <a href="/energy/v1/renewables/history/nor?begin=1980&end=2021">/energy/v1/renewables/history/nor?begin=1980&end=2021</a></p>

	<p>To register webhooks that are triggered based on any invocation: Call POST on /energy/v1/notifications/</p>

	<p>To register webhooks that are triggered based on invocations on a specific country: Call POST on /energy/v1/notifications/{country code?}</p>

	<p>To delete registered webhooks: Call DELETE on /energy/v1/notifications/{id}</p>

	<p>To view a specific webhook: Call GET on /energy/v1/notifications/{id}</p>

	<p>To view all registered webhooks: Call GET on /energy/v1/notifications/</p>

	<p>To view the availability of all the services this service depends on: /energy/v1/status/</p>
	<p>Example request: <a href="/energy/v1/status/">/energy/v1/status/</a></p>
</body>
</html>`
	if rr.Body.String() != expectedOutput {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expectedOutput)
	}
}
