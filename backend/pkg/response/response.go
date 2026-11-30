package response

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func JSON(w http.ResponseWriter, status int, payload APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func OK(w http.ResponseWriter, data any, message string) {
	JSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Created(w http.ResponseWriter, data any, message string) {
	JSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func BadRequest(w http.ResponseWriter, errMsg string) {
	JSON(w, http.StatusBadRequest, APIResponse{
		Success: false,
		Error:   errMsg,
	})
}

func NotFound(w http.ResponseWriter, errMsg string) {
	JSON(w, http.StatusNotFound, APIResponse{
		Success: false,
		Error:   errMsg,
	})
}

func InternalError(w http.ResponseWriter, errMsg string) {
	JSON(w, http.StatusInternalServerError, APIResponse{
		Success: false,
		Error:   errMsg,
	})
}
