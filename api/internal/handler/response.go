package handler

import (
	"encoding/json"
	"net/http"
)

// ── Envelope types ────────────────────────────────────────────────────────────

// Response is the standard JSON envelope for all API responses.
type Response struct {
	Data  any           `json:"data"`
	Meta  *ResponseMeta `json:"meta,omitempty"`
	Error *APIError     `json:"error"`
}

// ResponseMeta carries optional pagination and aggregate metadata.
type ResponseMeta struct {
	Page        *PageMeta `json:"page,omitempty"`
	UnreadCount *int      `json:"unread_count,omitempty"`
}

// PageMeta describes a single page of cursor-based results.
type PageMeta struct {
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

// APIError is the structured error payload.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ── Writer helpers ────────────────────────────────────────────────────────────

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteData writes a successful response with the standard envelope.
func WriteData(w http.ResponseWriter, status int, data any) {
	WriteJSON(w, status, Response{Data: data, Error: nil})
}

// WritePage writes a paginated response with the standard envelope.
func WritePage(w http.ResponseWriter, data any, nextCursor string, hasMore bool) {
	WriteJSON(w, http.StatusOK, Response{
		Data: data,
		Meta: &ResponseMeta{
			Page: &PageMeta{NextCursor: nextCursor, HasMore: hasMore},
		},
		Error: nil,
	})
}

// WriteError writes a structured API error response.
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, Response{
		Data:  nil,
		Error: &APIError{Code: httpCodeToName(status), Message: msg},
	})
}

// WriteAPIError writes a fully structured error with a custom code.
func WriteAPIError(w http.ResponseWriter, status int, code, msg string, details any) {
	WriteJSON(w, status, Response{
		Data:  nil,
		Error: &APIError{Code: code, Message: msg, Details: details},
	})
}

// Decode decodes the request body into dst. Returns false and writes 400 on error.
func Decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		WriteAPIError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body: "+err.Error(), nil)
		return false
	}
	return true
}

func httpCodeToName(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "BAD_REQUEST"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusConflict:
		return "CONFLICT"
	case http.StatusUnprocessableEntity:
		return "VALIDATION_ERROR"
	case http.StatusTooManyRequests:
		return "RATE_LIMITED"
	default:
		return "INTERNAL_ERROR"
	}
}
