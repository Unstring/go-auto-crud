package controller

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-crud-api/internal/record"
)

// RecordController handles /records/* endpoints
type RecordController struct {
	service   *record.Service
	responder *Responder
}

func NewRecordController(service *record.Service, responder *Responder) *RecordController {
	return &RecordController{service: service, responder: responder}
}

func (rc *RecordController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Path: /records/{table}[/{id}]
	parts := splitPath(r.URL.Path)
	if len(parts) < 2 {
		rc.responder.Error(w, ErrRouteNotFound, r.URL.Path)
		return
	}

	tableName := parts[1]
	params := parseQueryParams(r)

	switch r.Method {
	case http.MethodGet:
		if len(parts) >= 3 {
			rc.read(w, r, tableName, parts[2], params)
		} else {
			rc.list(w, r, tableName, params)
		}
	case http.MethodPost:
		rc.create(w, r, tableName, params)
	case http.MethodPut:
		if len(parts) < 3 {
			rc.responder.Error(w, ErrRouteNotFound, r.URL.Path)
			return
		}
		rc.update(w, r, tableName, parts[2], params)
	case http.MethodDelete:
		if len(parts) < 3 {
			rc.responder.Error(w, ErrRouteNotFound, r.URL.Path)
			return
		}
		rc.delete(w, r, tableName, parts[2], params)
	case http.MethodPatch:
		if len(parts) < 3 {
			rc.responder.Error(w, ErrRouteNotFound, r.URL.Path)
			return
		}
		rc.increment(w, r, tableName, parts[2], params)
	default:
		rc.responder.Error(w, ErrOperationNotSupported, r.Method)
	}
}

func (rc *RecordController) list(w http.ResponseWriter, r *http.Request, tableName string, params map[string][]string) {
	if !rc.service.HasTable(tableName) {
		rc.responder.Error(w, ErrTableNotFound, tableName)
		return
	}
	result, err := rc.service.List(tableName, params)
	if err != nil {
		rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
		return
	}
	rc.responder.Success(w, result)
}

func (rc *RecordController) read(w http.ResponseWriter, r *http.Request, tableName, idStr string, params map[string][]string) {
	if !rc.service.HasTable(tableName) {
		rc.responder.Error(w, ErrTableNotFound, tableName)
		return
	}
	if !rc.service.HasPrimaryKey(tableName) {
		rc.responder.Error(w, ErrPrimaryKeyNotFound, tableName)
		return
	}

	ids := strings.Split(idStr, ",")
	if len(ids) > 1 {
		// Batch read
		results := make([]interface{}, len(ids))
		hasError := false
		for i, id := range ids {
			rec, err := rc.service.Read(tableName, id, params)
			if err != nil {
				results[i] = NewAPIError(ErrUnknown, err.Error())
				hasError = true
			} else if rec == nil {
				results[i] = NewAPIError(ErrRecordNotFound, id)
				hasError = true
			} else {
				results[i] = rec
			}
		}
		rc.responder.Multi(w, results, hasError)
		return
	}

	rec, err := rc.service.Read(tableName, idStr, params)
	if err != nil {
		rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
		return
	}
	if rec == nil {
		rc.responder.Error(w, ErrRecordNotFound, idStr)
		return
	}
	rc.responder.Success(w, rec)
}

func (rc *RecordController) create(w http.ResponseWriter, r *http.Request, tableName string, params map[string][]string) {
	if !rc.service.HasTable(tableName) {
		rc.responder.Error(w, ErrTableNotFound, tableName)
		return
	}
	if !rc.service.HasPrimaryKey(tableName) {
		rc.responder.Error(w, ErrPrimaryKeyNotFound, tableName)
		return
	}
	if rc.service.GetType(tableName) != "table" {
		rc.responder.Error(w, ErrOperationNotSupported, "create")
		return
	}

	body, err := parseBody(r)
	if err != nil {
		rc.responder.Error(w, ErrHTTPMessageNotReadable, "")
		return
	}

	switch v := body.(type) {
	case []interface{}:
		// Batch create
		tx, err := rc.service.BeginTx()
		if err != nil {
			rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
			return
		}
		results := make([]interface{}, len(v))
		hasError := false
		for i, item := range v {
			rec, ok := item.(map[string]interface{})
			if !ok {
				results[i] = NewAPIError(ErrHTTPMessageNotReadable, "")
				hasError = true
				continue
			}
			id, err := rc.service.Create(tx, tableName, rec, params)
			if err != nil {
				results[i] = NewAPIError(ErrUnknown, err.Error())
				hasError = true
			} else {
				results[i] = id
			}
		}
		if hasError {
			tx.Rollback()
		} else {
			tx.Commit()
		}
		rc.responder.Multi(w, results, hasError)
	case map[string]interface{}:
		id, err := rc.service.Create(nil, tableName, v, params)
		if err != nil {
			rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
			return
		}
		rc.responder.Success(w, id)
	default:
		rc.responder.Error(w, ErrHTTPMessageNotReadable, "")
	}
}

func (rc *RecordController) update(w http.ResponseWriter, r *http.Request, tableName, idStr string, params map[string][]string) {
	if !rc.service.HasTable(tableName) {
		rc.responder.Error(w, ErrTableNotFound, tableName)
		return
	}
	if !rc.service.HasPrimaryKey(tableName) {
		rc.responder.Error(w, ErrPrimaryKeyNotFound, tableName)
		return
	}
	if rc.service.GetType(tableName) != "table" {
		rc.responder.Error(w, ErrOperationNotSupported, "update")
		return
	}

	ids := strings.Split(idStr, ",")
	body, err := parseBody(r)
	if err != nil {
		rc.responder.Error(w, ErrHTTPMessageNotReadable, "")
		return
	}

	switch v := body.(type) {
	case []interface{}:
		if len(ids) != len(v) {
			rc.responder.Error(w, ErrArgumentCountMismatch, idStr)
			return
		}
		tx, err := rc.service.BeginTx()
		if err != nil {
			rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
			return
		}
		results := make([]interface{}, len(ids))
		hasError := false
		for i, id := range ids {
			rec, ok := v[i].(map[string]interface{})
			if !ok {
				results[i] = NewAPIError(ErrHTTPMessageNotReadable, "")
				hasError = true
				continue
			}
			n, err := rc.service.Update(tx, tableName, id, rec, params)
			if err != nil {
				results[i] = NewAPIError(ErrUnknown, err.Error())
				hasError = true
			} else {
				results[i] = n
			}
		}
		if hasError {
			tx.Rollback()
		} else {
			tx.Commit()
		}
		rc.responder.Multi(w, results, hasError)
	case map[string]interface{}:
		if len(ids) != 1 {
			rc.responder.Error(w, ErrArgumentCountMismatch, idStr)
			return
		}
		n, err := rc.service.Update(nil, tableName, idStr, v, params)
		if err != nil {
			rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
			return
		}
		rc.responder.Success(w, n)
	default:
		rc.responder.Error(w, ErrHTTPMessageNotReadable, "")
	}
}

func (rc *RecordController) delete(w http.ResponseWriter, r *http.Request, tableName, idStr string, params map[string][]string) {
	if !rc.service.HasTable(tableName) {
		rc.responder.Error(w, ErrTableNotFound, tableName)
		return
	}
	if !rc.service.HasPrimaryKey(tableName) {
		rc.responder.Error(w, ErrPrimaryKeyNotFound, tableName)
		return
	}
	if rc.service.GetType(tableName) != "table" {
		rc.responder.Error(w, ErrOperationNotSupported, "delete")
		return
	}

	ids := strings.Split(idStr, ",")
	if len(ids) > 1 {
		tx, err := rc.service.BeginTx()
		if err != nil {
			rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
			return
		}
		results := make([]interface{}, len(ids))
		hasError := false
		for i, id := range ids {
			n, err := rc.service.Delete(tx, tableName, id, params)
			if err != nil {
				results[i] = NewAPIError(ErrUnknown, err.Error())
				hasError = true
			} else {
				results[i] = n
			}
		}
		if hasError {
			tx.Rollback()
		} else {
			tx.Commit()
		}
		rc.responder.Multi(w, results, hasError)
		return
	}

	n, err := rc.service.Delete(nil, tableName, idStr, params)
	if err != nil {
		rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
		return
	}
	rc.responder.Success(w, n)
}

func (rc *RecordController) increment(w http.ResponseWriter, r *http.Request, tableName, idStr string, params map[string][]string) {
	if !rc.service.HasTable(tableName) {
		rc.responder.Error(w, ErrTableNotFound, tableName)
		return
	}
	if !rc.service.HasPrimaryKey(tableName) {
		rc.responder.Error(w, ErrPrimaryKeyNotFound, tableName)
		return
	}
	if rc.service.GetType(tableName) != "table" {
		rc.responder.Error(w, ErrOperationNotSupported, "increment")
		return
	}

	ids := strings.Split(idStr, ",")
	body, err := parseBody(r)
	if err != nil {
		rc.responder.Error(w, ErrHTTPMessageNotReadable, "")
		return
	}

	switch v := body.(type) {
	case []interface{}:
		if len(ids) != len(v) {
			rc.responder.Error(w, ErrArgumentCountMismatch, idStr)
			return
		}
		tx, err := rc.service.BeginTx()
		if err != nil {
			rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
			return
		}
		results := make([]interface{}, len(ids))
		hasError := false
		for i, id := range ids {
			rec, ok := v[i].(map[string]interface{})
			if !ok {
				results[i] = NewAPIError(ErrHTTPMessageNotReadable, "")
				hasError = true
				continue
			}
			n, err := rc.service.Increment(tx, tableName, id, rec, params)
			if err != nil {
				results[i] = NewAPIError(ErrUnknown, err.Error())
				hasError = true
			} else {
				results[i] = n
			}
		}
		if hasError {
			tx.Rollback()
		} else {
			tx.Commit()
		}
		rc.responder.Multi(w, results, hasError)
	case map[string]interface{}:
		if len(ids) != 1 {
			rc.responder.Error(w, ErrArgumentCountMismatch, idStr)
			return
		}
		n, err := rc.service.Increment(nil, tableName, idStr, v, params)
		if err != nil {
			rc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
			return
		}
		rc.responder.Success(w, n)
	default:
		rc.responder.Error(w, ErrHTTPMessageNotReadable, "")
	}
}

// helpers

func splitPath(path string) []string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	var result []string
	for _, p := range parts {
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func parseQueryParams(r *http.Request) map[string][]string {
	return r.URL.Query()
}

func parseBody(r *http.Request) (interface{}, error) {
	var result interface{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}
