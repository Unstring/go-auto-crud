package controller

import (
	"fmt"
	"net/http"
	"strings"
)

// Error codes matching PHP-CRUD-API
const (
	ErrRouteNotFound          = 1000
	ErrTableNotFound          = 1001
	ErrArgumentCountMismatch  = 1002
	ErrRecordNotFound         = 1003
	ErrOriginForbidden        = 1004
	ErrColumnNotFound         = 1005
	ErrTableAlreadyExists     = 1006
	ErrColumnAlreadyExists    = 1007
	ErrHTTPMessageNotReadable = 1008
	ErrDuplicateKeyException  = 1009
	ErrDataIntegrityViolation = 1010
	ErrAuthenticationRequired = 1011
	ErrAuthenticationFailed   = 1012
	ErrInputValidationFailed  = 1013
	ErrOperationForbidden     = 1014
	ErrOperationNotSupported  = 1015
	ErrTemporarilyBlocked     = 1016
	ErrBadXSRFToken           = 1017
	ErrOnlyAJAXAllowed        = 1018
	ErrPaginationForbidden    = 1019
	ErrUserAlreadyExists      = 1020
	ErrPasswordTooShort       = 1021
	ErrUsernameEmpty          = 1022
	ErrPrimaryKeyNotFound     = 1023
	ErrUnknown                = 9999
)

var errorMessages = map[int]string{
	ErrRouteNotFound:          "Route '%s' not found",
	ErrTableNotFound:          "Table '%s' not found",
	ErrArgumentCountMismatch:  "Argument count mismatch in '%s'",
	ErrRecordNotFound:         "Record '%s' not found",
	ErrOriginForbidden:        "Origin '%s' is forbidden",
	ErrColumnNotFound:         "Column '%s' not found",
	ErrTableAlreadyExists:     "Table '%s' already exists",
	ErrColumnAlreadyExists:    "Column '%s' already exists",
	ErrHTTPMessageNotReadable: "Cannot read HTTP message",
	ErrDuplicateKeyException:  "Duplicate key exception",
	ErrDataIntegrityViolation: "Data integrity violation",
	ErrAuthenticationRequired: "Authentication required",
	ErrAuthenticationFailed:   "Authentication failed for '%s'",
	ErrInputValidationFailed:  "Input validation failed for '%s'",
	ErrOperationForbidden:     "Operation forbidden",
	ErrOperationNotSupported:  "Operation '%s' not supported",
	ErrTemporarilyBlocked:     "Temporary or permanently blocked",
	ErrBadXSRFToken:           "Bad or missing XSRF token",
	ErrOnlyAJAXAllowed:        "Only AJAX requests allowed for '%s'",
	ErrPaginationForbidden:    "Pagination forbidden",
	ErrUserAlreadyExists:      "User '%s' already exists",
	ErrPasswordTooShort:       "Password too short",
	ErrUsernameEmpty:          "Username is empty or only whitespaces",
	ErrPrimaryKeyNotFound:     "Primary key for table '%s' not found",
	ErrUnknown:                "%s",
}

var errorStatus = map[int]int{
	ErrRouteNotFound:          http.StatusNotFound,
	ErrTableNotFound:          http.StatusNotFound,
	ErrArgumentCountMismatch:  http.StatusUnprocessableEntity,
	ErrRecordNotFound:         http.StatusNotFound,
	ErrOriginForbidden:        http.StatusForbidden,
	ErrColumnNotFound:         http.StatusNotFound,
	ErrTableAlreadyExists:     http.StatusConflict,
	ErrColumnAlreadyExists:    http.StatusConflict,
	ErrHTTPMessageNotReadable: http.StatusUnprocessableEntity,
	ErrDuplicateKeyException:  http.StatusConflict,
	ErrDataIntegrityViolation: http.StatusConflict,
	ErrAuthenticationRequired: http.StatusUnauthorized,
	ErrAuthenticationFailed:   http.StatusForbidden,
	ErrInputValidationFailed:  http.StatusUnprocessableEntity,
	ErrOperationForbidden:     http.StatusForbidden,
	ErrOperationNotSupported:  http.StatusMethodNotAllowed,
	ErrTemporarilyBlocked:     http.StatusForbidden,
	ErrBadXSRFToken:           http.StatusForbidden,
	ErrOnlyAJAXAllowed:        http.StatusForbidden,
	ErrPaginationForbidden:    http.StatusForbidden,
	ErrUserAlreadyExists:      http.StatusConflict,
	ErrPasswordTooShort:       http.StatusUnprocessableEntity,
	ErrUsernameEmpty:          http.StatusUnprocessableEntity,
	ErrPrimaryKeyNotFound:     http.StatusNotFound,
	ErrUnknown:                http.StatusInternalServerError,
}

// APIError represents an API error response
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewAPIError(code int, argument string) *APIError {
	msg, ok := errorMessages[code]
	if !ok {
		code = ErrUnknown
		msg = errorMessages[ErrUnknown]
	}
	// Only interpolate if the message contains a format verb
	if argument != "" && strings.Contains(msg, "%") {
		msg = fmt.Sprintf(msg, argument)
	} else if argument != "" && !strings.Contains(msg, "%") {
		// append detail only for unknown/generic errors
		if code == ErrUnknown || code == ErrOperationForbidden {
			msg = msg + ": " + argument
		}
	}
	return &APIError{Code: code, Message: msg}
}

func GetErrorStatus(code int) int {
	if status, ok := errorStatus[code]; ok {
		return status
	}
	return http.StatusInternalServerError
}
