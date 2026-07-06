package transport

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// ErrorCode is the Solaris-specific error classification.
type ErrorCode string

// Known Solaris error codes.
const (
	ErrorCodeUnauthorized        ErrorCode = "unauthorized"
	ErrorCodeForbidden           ErrorCode = "forbidden"
	ErrorCodeNotFound            ErrorCode = "not_found"
	ErrorCodeConflict            ErrorCode = "conflict"
	ErrorCodeUnprocessableEntity ErrorCode = "unprocessable_entity"
	ErrorCodeRateLimited         ErrorCode = "rate_limited"
	ErrorCodeInternalServerError ErrorCode = "internal_server_error"
	ErrorCodeServiceUnavailable  ErrorCode = "service_unavailable"
	ErrorCodeBadGateway          ErrorCode = "bad_gateway"
	ErrorCodeTimeout             ErrorCode = "timeout"
	ErrorCodeNetworkError        ErrorCode = "network_error"
	ErrorCodeInvalidParams       ErrorCode = "invalid_params"
	ErrorCodeValidationError     ErrorCode = "validation_error"
	ErrorCodeUnknown             ErrorCode = "unknown"
)

// ErrorDetail holds a single structured error from the Solaris API.
type ErrorDetail struct {
	Title  string `json:"title,omitempty"`
	Detail string `json:"detail,omitempty"`
	Code   string `json:"code,omitempty"`
}

// SolarisError is returned by all client methods on API or transport failure.
// Use errors.As to unwrap it from the error chain.
type SolarisError struct {
	// Code is the Solaris error classification.
	Code ErrorCode
	// Status is the HTTP response status code, or 0 for transport errors.
	Status int
	// Message is a human-readable summary.
	Message string
	// Details contains structured field-level validation errors.
	Details []ErrorDetail
	// RequestID is the x-request-id header value, useful for Solaris support.
	RequestID string
	// ChangeRequestID is set when SCA is required before the action proceeds.
	ChangeRequestID string
}

// Error implements the error interface.
func (e *SolarisError) Error() string {
	if e.Status != 0 {
		return fmt.Sprintf("solaris [%d %s]: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("solaris [%s]: %s", e.Code, e.Message)
}

// IsChangeRequestRequired returns true when SCA must be completed first.
func (e *SolarisError) IsChangeRequestRequired() bool { return e.ChangeRequestID != "" }

// IsNotFound returns true for HTTP 404 responses.
func (e *SolarisError) IsNotFound() bool { return e.Status == http.StatusNotFound }

// IsRateLimited returns true for HTTP 429 responses.
func (e *SolarisError) IsRateLimited() bool { return e.Status == http.StatusTooManyRequests }

// IsServerError returns true for HTTP 5xx responses.
func (e *SolarisError) IsServerError() bool { return e.Status >= 500 }

// ── Constructors ──────────────────────────────────────────────────────────────

// ErrorFromResponse constructs a SolarisError from an HTTP error response.
func ErrorFromResponse(status int, body []byte, header http.Header) *SolarisError {
	raw := make(map[string]json.RawMessage)
	// Best-effort JSON parse; we proceed even if the body is not valid JSON.
	if err := json.Unmarshal(body, &raw); err != nil {
		return &SolarisError{
			Code:      codeForStatus(status),
			Status:    status,
			Message:   fmt.Sprintf("HTTP %d", status),
			RequestID: header.Get("x-request-id"),
		}
	}
	return &SolarisError{
		Code:            codeForStatus(status),
		Status:          status,
		Message:         extractMessage(raw, status),
		Details:         extractDetails(raw),
		RequestID:       header.Get("x-request-id"),
		ChangeRequestID: extractChangeRequestID(raw),
	}
}

// ErrorTimeout constructs a timeout SolarisError.
func ErrorTimeout() *SolarisError {
	return &SolarisError{Code: ErrorCodeTimeout, Message: "request timed out"}
}

// ErrorNetwork constructs a network-level SolarisError.
func ErrorNetwork(err error) *SolarisError {
	return &SolarisError{Code: ErrorCodeNetworkError, Message: "network error: " + err.Error()}
}

// ErrorInvalidParams constructs a validation SolarisError.
func ErrorInvalidParams(msg string) *SolarisError {
	return &SolarisError{Code: ErrorCodeInvalidParams, Message: msg}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func codeForStatus(status int) ErrorCode {
	switch status {
	case 401:
		return ErrorCodeUnauthorized
	case 403:
		return ErrorCodeForbidden
	case 404:
		return ErrorCodeNotFound
	case 409:
		return ErrorCodeConflict
	case 422:
		return ErrorCodeUnprocessableEntity
	case 429:
		return ErrorCodeRateLimited
	case 500:
		return ErrorCodeInternalServerError
	case 502:
		return ErrorCodeBadGateway
	case 503:
		return ErrorCodeServiceUnavailable
	default:
		return ErrorCodeUnknown
	}
}

func extractDetails(raw map[string]json.RawMessage) []ErrorDetail {
	if v, ok := raw["errors"]; ok {
		var details []ErrorDetail
		if json.Unmarshal(v, &details) == nil {
			return details
		}
	}
	if v, ok := raw["error"]; ok {
		var d ErrorDetail
		if json.Unmarshal(v, &d) == nil {
			return []ErrorDetail{d}
		}
	}
	return nil
}

func extractMessage(raw map[string]json.RawMessage, status int) string {
	if v, ok := raw["errors"]; ok {
		var arr []map[string]json.RawMessage
		if json.Unmarshal(v, &arr) == nil && len(arr) > 0 {
			for _, key := range []string{"title", "detail"} {
				if t, ok2 := arr[0][key]; ok2 {
					var s string
					if json.Unmarshal(t, &s) == nil {
						return s
					}
				}
			}
		}
	}
	if v, ok := raw["error"]; ok {
		var obj map[string]json.RawMessage
		if json.Unmarshal(v, &obj) == nil {
			if m, ok2 := obj["message"]; ok2 {
				var s string
				if json.Unmarshal(m, &s) == nil {
					return s
				}
			}
		}
	}
	if v, ok := raw["message"]; ok {
		var s string
		if json.Unmarshal(v, &s) == nil {
			return s
		}
	}
	return fmt.Sprintf("HTTP %d", status)
}

func extractChangeRequestID(raw map[string]json.RawMessage) string {
	if v, ok := raw["change_request_id"]; ok {
		var s string
		if json.Unmarshal(v, &s) == nil {
			return s
		}
	}
	return ""
}
