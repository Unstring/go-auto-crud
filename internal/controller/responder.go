package controller

import (
	"encoding/json"
	"net/http"
)

// Responder writes JSON responses
type Responder struct {
	debug bool
}

func NewResponder(debug bool) *Responder {
	return &Responder{debug: debug}
}

func (r *Responder) Success(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

func (r *Responder) Error(w http.ResponseWriter, code int, argument string) {
	apiErr := NewAPIError(code, argument)
	status := GetErrorStatus(code)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(apiErr)
}

func (r *Responder) Multi(w http.ResponseWriter, results []interface{}, hasError bool) {
	status := http.StatusOK
	if hasError {
		status = http.StatusFailedDependency
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(results)
}

func (r *Responder) ErrorWithException(w http.ResponseWriter, code int, argument string, err error) {
	apiErr := NewAPIError(code, argument)
	status := GetErrorStatus(code)
	w.Header().Set("Content-Type", "application/json")
	if r.debug && err != nil {
		w.Header().Set("X-Exception-Message", err.Error())
	}
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(apiErr)
}
