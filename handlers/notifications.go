package handlers

import (
	"assignment2/constants"
	"assignment2/structs"
	"assignment2/utils"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

//TODO: clean up documentation

// NotificationHandler Handler for registering and viewing webhooks
// Returns a handler function.
// Used for passing down webhookStorage
func NotificationHandler(webhooks utils.WebhookManager) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getWebhooks(w, r, webhooks)
		case http.MethodPost:
			registerWebhook(w, r, webhooks)
		case http.MethodDelete:
			deleteWebhook(w, r, webhooks)
		default:
			log.Println("No implementation for method " + r.Method)
			http.Error(w, http.StatusText(http.StatusNotImplemented),
				http.StatusNotImplemented)
		}
	}
}

// Register a webhook only works on post requests.
// Registers a webhook from post body. The webhook id will then be displayed
// to user.
func registerWebhook(w http.ResponseWriter, r *http.Request,
	webhooks utils.WebhookManager) {

	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)

	if err != nil {
		log.Println("An error occurred when registering webhook: ", err.Error())
		http.Error(w, "Reading webhook failed", http.StatusInternalServerError)
		return
	}

	var webhook structs.StoredWebhook

	// TODO :check length of body
	err = json.Unmarshal(body, &webhook)

	if err != nil {
		log.Println("An error occurred when marshalling webhook: ", err.Error())
		http.Error(w, "Invalid webhook body", http.StatusBadRequest)
		return
	}

	event, err := getEventQuery(r)

	if err != nil {
		log.Println("An error occurred when getting event query: ", err.Error())
		http.Error(w, http.StatusText(http.StatusBadRequest)+". Invalid query type. Try "+
			constants.EVENT_QUERY+"="+constants.COUNTRY_EVENT+" or "+constants.COUNTRY_CACHE+
			"="+constants.ENDPOINT_EVENT, http.StatusBadRequest)
		return
	}
	webhook.Event = event

	// Remove country field if event is not country
	if webhook.Event != constants.COUNTRY_EVENT {
		webhook.Country = ""
	}

	// check if the correct struct is given

	// check if the right amount of calls is given
	if webhook.Calls < 1 {
		errorMsg := "invalid webhook body:" +
			"need a value of 1 or more in field call, got:" +
			strconv.Itoa(webhook.Calls)

		log.Println(errorMsg)
		http.Error(w, errorMsg, http.StatusBadRequest)
		return
	}

	// check if url is given
	if len(webhook.Url) == 0 {
		errorMsg := "no webhook url given"
		log.Println(errorMsg)
		http.Error(w, errorMsg, http.StatusBadRequest)
		return
	}

	// check if country is valid
	// Country can either be 3 letter or not available
	if len(webhook.Country) != 0 && len(webhook.Country) != 3 {
		errorMsg := "invalid field country, country can either be empty or in alpha-3 format"
		log.Println(errorMsg)
		http.Error(w, errorMsg, http.StatusBadRequest)
		return
	}

	// Turn country code to uppercase
	webhook.Country = strings.ToUpper(webhook.Country)

	// anonymous struct
	idStruct := struct {
		Id string `json:"webhook_id"`
	}{}

	idStruct.Id, err = webhooks.Add(webhook)

	if err != nil {
		log.Println("Failed to add webhook to storage: ", err.Error())
		http.Error(w, "Failed to add webhook", http.StatusInternalServerError)
		return
	}

	encodedWebhook, err3 := json.Marshal(idStruct)

	if err3 != nil {
		log.Println("Failed to marshal webhook id: ", err.Error())
		http.Error(w, "Failed to display webhook", http.StatusInternalServerError)
		return
	}

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, err = fmt.Fprint(w, string(encodedWebhook))
	if err != nil {
		log.Println("Error using fmt.Fprint function: ", err.Error())
		http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
	}
}

// Delete a webhook with id of webhook
//
// Request:
// Method: DELETE
// Path: /energy/v1/notifications/{id}
//
// Response:
//
//	to be decided
func deleteWebhook(w http.ResponseWriter, r *http.Request, webhooks utils.WebhookManager) {
	w.Header().Add("content-type", "application/json")
	url := r.URL.String()
	urlSplit := strings.Split(url, "/")
	id := ""
	if len(urlSplit) > 4 {
		id = urlSplit[4]
	}

	if strings.Compare("", id) == 0 {
		http.Error(w, "Webhook ID is missing", http.StatusBadRequest)
		return
	}

	err := webhooks.Remove(id)
	if err != nil {
		log.Println("Error when deleting webhook by id: ", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// Displays registered webhook or webhooks.
// Displays specific webhook if id is given in url path.
// Plural if no id is given in path.
//
// Request
//
//	Method: GET
//	Path: /energy/v1/notifications/{id} or Path: /energy/v1/notifications/
//
// Example response:
//
//	{
//	"webhook_id": "OIdksUDwveiwe",
//	"url": "https://localhost:8080/client/",
//	"country": "NOR",
//	"calls": 5
//	}
//
// Example response for plural:
// [
//
//	{
//	   "webhook_id": "OIdksUDwveiwe",
//	   "url": "https://localhost:8080/client/",
//	   "country": "NOR",
//	   "calls": 5
//	},
//	{
//	   "webhook_id": "DiSoisivucios",
//	   "url": "https://localhost:8081/anotherClient/",
//	   "country": "SWE",
//	   "calls": 2
//	},
//	...
//
// ]

// getWebhooks
// Gets the webhooks registered in firebase
func getWebhooks(w http.ResponseWriter, r *http.Request,
	webhooks utils.WebhookManager) {
	w.Header().Add("content-type", "application/json")
	url := r.URL.Path
	urlSplit := strings.Split(url, "/")
	id := ""
	if len(urlSplit) > 4 {
		id = urlSplit[4]
	}

	query, err := getEventQuery(r)
	if err != nil {
		log.Println("Error with getting the event query: ", err)
		http.Error(w, http.StatusText(http.StatusBadRequest)+". Invalid query type. Try "+
			constants.EVENT_QUERY+"="+constants.COUNTRY_EVENT+" or "+constants.COUNTRY_CACHE+
			"="+constants.ENDPOINT_EVENT, http.StatusBadRequest)
		return
	}

	webhooksFound := make([]structs.DisplayedWebhook, 0)

	if strings.Compare("", id) != 0 {
		webhook, err, notOk := webhooks.Get(query, id)
		if err != nil {
			if notOk {
				log.Println("Error when getting webhook by id: ", err)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
		} else {
			webhooksFound = append(webhooksFound, webhook)
		}
	} else {
		webhooksFound, err = webhooks.GetAll(query)
		if err != nil {
			log.Println(err)
			return
		}
	}

	enc := json.NewEncoder(w)
	err = enc.Encode(webhooksFound)

	if err != nil {
		log.Println(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError)
		return
	}
}

// getQuery
// Gets the event type from URL based on query
func getEventQuery(r *http.Request) (string, error) {
	query := r.URL.Query().Get(constants.EVENT_QUERY)
	switch query {
	case constants.COUNTRY_EVENT, "":
		return constants.COUNTRY_EVENT, nil
	case constants.ENDPOINT_EVENT:
		return constants.ENDPOINT_EVENT, nil
	default:
		return "", errors.New("invalid query type")
	}

}
