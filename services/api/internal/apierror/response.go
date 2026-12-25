package apierror

import (
	"encoding/json"
	"log"
	"net/http"
)

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

func WriteError(w http.ResponseWriter, statusCode int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorDetails := ErrorDetail{
		Code:    code,
		Message: message,
	}

	response := &ErrorResponse{
		Error: errorDetails,
	}
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("Enocoding error: %q", err)
	}

}
