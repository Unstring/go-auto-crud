package controller

import (
	"net/http"

	"github.com/go-crud-api/internal/record"
)

// StatusController handles /status endpoint
type StatusController struct {
	service   *record.Service
	responder *Responder
}

func NewStatusController(service *record.Service, responder *Responder) *StatusController {
	return &StatusController{service: service, responder: responder}
}

func (sc *StatusController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sc.responder.Error(w, ErrOperationNotSupported, r.Method)
		return
	}
	ping := sc.service.Ping()
	sc.responder.Success(w, map[string]interface{}{
		"db": map[string]interface{}{
			"ping": ping,
		},
	})
}
