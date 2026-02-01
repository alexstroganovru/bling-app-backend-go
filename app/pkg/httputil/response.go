package httputil

import (
	"encoding/json"
	"errors"
	"net/http"
)

var (
	ErrInvalidRespond = errors.New("invalid response body")
)

// RespondJSON sends a JSON response with the given status code.
func RespondJSON(w http.ResponseWriter, statusCode int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	return json.NewEncoder(w).Encode(data)
	/*
		if err := json.NewEncoder(w).Encode(data); err != nil {
			return ErrInvalidRespond
		}

		return nil
	*/
}

// RespondError sends an error response with the given status code and message.
// It optionally includes details if provided.
func RespondError(w http.ResponseWriter, statusCode int, err error, details ...interface{}) error {
	response := map[string]interface{}{"error": err.Error()}
	if len(details) > 0 {
		response["details"] = details[0]
	}

	return RespondJSON(w, statusCode, response)
}
