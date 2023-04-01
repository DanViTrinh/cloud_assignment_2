package structs

// Status
// A struct for status
type Status struct {
	countries_api   int     `json:"countriesapi"`
	notification_db int     `json:"notification_db"`
	webhooks        int     `json:"webhooks"`
	Version         string  `json:"version"`
	Uptime          float64 `json:"uptime"`
}

type CountryInfo struct {
	Name      string
	Code      string
	Year      int
	Renewable float64
}
