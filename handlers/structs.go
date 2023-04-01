package handlers

// Status
//A struct for status
type Status struct {
	countries_api   string  `json:"countriesapi"`
	notification_db string  `json:"notification_db"`
	webhooks        int     `json:"webhooks"`
	Version         string  `json:"version"`
	Uptime          float64 `json:"uptime"`
}
