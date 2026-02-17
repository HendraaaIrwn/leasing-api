package httpx

import (
	"encoding/json"
	"net/http"
)

// BaseResponse is the common response envelope.
type BaseResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
	Error   any    `json:"error,omitempty"`
}

// ErrorPayload contains structured error details.
type ErrorPayload struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// WriteJSON encodes payload to JSON and writes status code.
func WriteJSON(w http.ResponseWriter, status int, payload BaseResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// OK writes a successful response.
func OK(w http.ResponseWriter, message string, data any) {
	WriteJSON(w, http.StatusOK, BaseResponse{Success: true, Message: message, Data: data})
}

// Created writes a successful created response.
func Created(w http.ResponseWriter, message string, data any) {
	WriteJSON(w, http.StatusCreated, BaseResponse{Success: true, Message: message, Data: data})
}

// Error writes a failure response with structured error payload.
func Error(w http.ResponseWriter, status int, code, message string, details any) {
	WriteJSON(w, status, BaseResponse{
		Success: false,
		Message: message,
		Error: ErrorPayload{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}
