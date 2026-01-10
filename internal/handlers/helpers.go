package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/charmbracelet/log"
)

// SendJSONResponse returns a JSON response with any payload type
func SendJSONResponse(w http.ResponseWriter, code int, payload any) {
	w.Header().Set(ContentTypeHeader, ApplicationJSONType)
	data, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(code)
	_, err = w.Write(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Error(BadHTTPWriteMsg, "err", err)
	}
}

// SendErrorResponse sends an error HTTP response
func SendErrorResponse(w http.ResponseWriter, code int, msg string, err error) {
	if len(msg) == 0 {
		msg = GenericInternalServerErrorMsg
	}
	if err != nil {
		log.Error(msg, "err", err)
	}
	if code > 499 {
		log.Error(msg, "err", err)
	}
	type errorResponse struct {
		Error string `json:"error"`
	}
	SendJSONResponse(w, code, errorResponse{
		Error: msg,
	})
}
