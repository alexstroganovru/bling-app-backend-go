package httputil

import (
	"encoding/json"
	"errors"
	"net/http"
)

var (
	ErrRequestBodyEmpty   = errors.New("request body is empty")
	ErrInvalidRequestBody = errors.New("invalid request body")
)

// DecodeJSON decodes the JSON body of the request into the target interface.
func DecodeJSON(r *http.Request, v interface{}) error {
	if r.Body == nil {
		return ErrRequestBodyEmpty
	}
	defer r.Body.Close()

	return json.NewDecoder(r.Body).Decode(v)
	/*
		if err := json.NewDecoder(r.Body).Decode(v); err != nil {
			return ErrInvalidRequestBody
		}

		return nil
	*/
}
