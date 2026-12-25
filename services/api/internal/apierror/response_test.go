package apierror

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	//Arrange
	rec := httptest.NewRecorder()

	//Act
	WriteError(rec, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")

	//Assert 1: check for the response code
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Status Code = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}

	//Assert 2: check for the content-type
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", got, "application/json")
	}

	//Assert 3: check for the response body
	var response ErrorResponse
	err := json.NewDecoder(rec.Body).Decode(&response)
	if err != nil {
		t.Fatalf("JSON decoding failed: %q", err)
	}

	if response.Error.Code != "method_not_allowed" {
		t.Errorf("Code = %q, want %q", response.Error.Code, "method_not_allowed")
	}

	if response.Error.Message != "Method not allowed" {
		t.Errorf("Message = %q, want %q", response.Error.Message, "Method not allowed")

	}

}
