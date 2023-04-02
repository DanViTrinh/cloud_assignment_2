package handlers

import (
	"log"
	"net/http"
)

func StatusHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		statusHandlerGet(w, r)
	default:
		log.Println("No implementation for method " + r.Method)
		http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
	}
}

func statusHandlerGet(w http.ResponseWriter, r *http.Request) {

}
