package structs

// Status
// A struct for status
type Status struct {
	Countries_api   int     `json:"countriesapi"`
	Notification_db int     `json:"notification_db"`
	Webhooks        int     `json:"webhooks"`
	Version         string  `json:"version"`
	Uptime          float64 `json:"uptime"`
}

type CountryInfo struct {
	Name      string
	Code      string
	Year      int
	Renewable float64
}

type CountryInfoAverage struct {
	Name      string  `json: "name"`
	Code      string  `json: "isoCode"`
	Renewable float64 `json: "percentage"`
}

type BorderCountry struct {
	Name    Name     `json:"name"`
	Borders []string `json:"borders"`
	Isocode string   `json:"cca2"`
}

type Name struct {
	Name string `json:"common"`
}
