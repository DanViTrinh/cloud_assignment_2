package structs

import "time"

// Status
// A struct for status
type Status struct {
	Countries_api   int     `json:"countriesapi"`
	Notification_db int     `json:"notification_db"`
	Webhooks        int     `json:"webhooks"`
	Version         string  `json:"version"`
	Uptime          float64 `json:"uptime"`
}

type RRecord interface {
	GetRenewable() float64
}

// CountryInfo is a struct that is the general representation of a record of
// country info. It is mainly used to send information to clients
type CountryInfo struct {
	Name      string
	Code      string
	Year      int
	Renewable float64
}

func (c CountryInfo) GetRenewable() float64 {
	return c.Renewable
}

// CountryInfoAverage is a struct that represents a country's average renewables
// over certain period
type CountryInfoAverage struct {
	Name      string  `json:"name"`
	Code      string  `json:"isoCode"`
	Renewable float64 `json:"percentage"`
}

func (c CountryInfoAverage) GetRenewable() float64 {
	return c.Renewable
}

// BorderCountry is a struct that represents a country's necessary information from the restcountries API.
type BorderCountry struct {
	Name    Name     `json:"name"`
	Borders []string `json:"borders"`
	Isocode string   `json:"cca3"`
}

// Name is a struct used for the purpose of finding the name of the country in the restcountries API.
type Name struct {
	Name string `json:"common"`
}

// StoredWebhook
// Represents how a webhook is stored.
// webhook is registered on amount of calls in a certain country.
// Field Calls represents how many times a country has to be called before the
// webhook invokes.
type StoredWebhook struct {
	Url          string `json:"url"`               // url of the client that registered webhook
	Country      string `json:"country,omitempty"` // country webhook is registered at
	Calls        int    `json:"calls"`             // amount of country calls before invocation
	CurrentCalls int    `json:"-"`                 // current amount of calls for country
	Event        string `json:"event"`             // The event that the webhook is subscribed for
}

// DisplayedWebhook
// Same webhook as StoredWebhook except it omits the CurrentCalls field
// and include the WebhookId field.
type DisplayedWebhook struct {
	WebHookId string `json:"webhook_id"`
	Url       string `json:"url"`
	Country   string `json:"country,omitempty"`
	Calls     int    `json:"calls"`
}

// TODO: make more general instead of holding Bordercountyr try holding interface
type CachedNeighbourCountry struct {
	DateAdded time.Time
	// DateAdded int
	// TimeStamp firestore.ServerTime
	Item BorderCountry
}
