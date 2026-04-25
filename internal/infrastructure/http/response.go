package http

import (
	"encoding/json"
	"net/http"
)

// ============================================================================
// STANDARD API RESPONSE ENVELOPE
// ============================================================================
// These types implement the JSON:API-inspired standard response format used
// across all HTTP adapters in the project. Every API response follows one of
// two shapes:
//
// Success (2xx):
//
//	{
//	  "success": true,
//	  "data": { ... },          // or [...]
//	  "message": "optional message"
//	}
//
// Error (4xx/5xx):
//
//	{
//	  "success": false,
//	  "error": {
//	    "code": "ERROR_CODE",
//	    "message": "Human-readable description",
//	    "details": "Optional debug/stack info"   // only in non-prod
//	  }
//	}
//
// Paginated:
//
//	{
//	  "success": true,
//	  "data": [ ... ],
//	  "pagination": {
//	    "page": 1,
//	    "per_page": 20,
//	    "total": 100,
//	    "total_pages": 5
//	  }
//	}
// ============================================================================

// APIResponse is the generic success envelope.
type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// ErrorDetail holds the structured error information.
type ErrorDetail struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// APIErrorResponse is the error envelope.
type APIErrorResponse struct {
	Success bool        `json:"success"`
	Error   ErrorDetail `json:"error"`
}

// Pagination holds pagination metadata.
type Pagination struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// PaginatedResponse is the paginated success envelope.
type PaginatedResponse struct {
	Success    bool       `json:"success"`
	Data       any        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// ============================================================================
// WRITER HELPERS
// ============================================================================

// WriteJSON marshals any payload and writes it as a JSON response with the
// given HTTP status code. It sets Content-Type to application/json.
func WriteJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, `{"success":false,"error":{"message":"failed to encode response"}}`, http.StatusInternalServerError)
	}
}

// WriteSuccess writes a standard success response with data and an optional
// message. Typically used for 2xx responses.
//
// Usage:
//
//	WriteSuccess(w, http.StatusCreated, order, "order created")
//	// → {"success":true,"data":{...},"message":"order created"}
func WriteSuccess(w http.ResponseWriter, statusCode int, data any, msg ...string) {
	resp := APIResponse{
		Success: true,
		Data:    data,
	}

	if len(msg) > 0 {
		resp.Message = msg[0]
	}

	WriteJSON(w, statusCode, resp)
}

// WriteError writes a standardised JSON error response with an HTTP status
// code, a human-readable message, and an optional underlying error for
// debug details.
//
// Usage:
//
//	WriteError(w, http.StatusNotFound, "ORDER_NOT_FOUND", "order not found", err)
//	// → {"success":false,"error":{"code":"ORDER_NOT_FOUND","message":"order not found","details":"..."}}
func WriteError(w http.ResponseWriter, statusCode int, code, message string, err error) {
	resp := APIErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	}

	if err != nil {
		resp.Error.Details = err.Error()
	}

	WriteJSON(w, statusCode, resp)
}

// WriteValidationError is a convenience wrapper for 422 Unprocessable Entity
// responses, typically used for request validation failures.
func WriteValidationError(w http.ResponseWriter, message string, err error) {
	WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", message, err)
}

// WriteNotFound is a convenience wrapper for 404 Not Found responses.
func WriteNotFound(w http.ResponseWriter, entity string, err error) {
	WriteError(w, http.StatusNotFound, "NOT_FOUND", entity+" not found", err)
}

// WriteInternalError is a convenience wrapper for 500 Internal Server Error.
// In production, the underlying error details should be logged, not exposed.
func WriteInternalError(w http.ResponseWriter, message string, err error) {
	WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", message, err)
}

// WritePaginated writes a paginated success response.
func WritePaginated(w http.ResponseWriter, data any, page, perPage, total int) {
	totalPages := 0
	if perPage > 0 {
		totalPages = (total + perPage - 1) / perPage
	}

	resp := PaginatedResponse{
		Success: true,
		Data:    data,
		Pagination: Pagination{
			Page:       page,
			PerPage:    perPage,
			Total:      total,
			TotalPages: totalPages,
		},
	}

	WriteJSON(w, http.StatusOK, resp)
}
