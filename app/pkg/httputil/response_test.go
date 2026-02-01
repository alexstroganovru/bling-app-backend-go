package httputil

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRespondJSON(t *testing.T) {
	t.Run("Valid data", func(t *testing.T) {
		w := httptest.NewRecorder()
		data := map[string]string{"message": "success"}

		err := RespondJSON(w, http.StatusOK, data)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response map[string]string
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "success", response["message"])
	})

	t.Run("Encoding error", func(t *testing.T) {
		w := httptest.NewRecorder()
		// Channel cannot be marshaled to JSON
		data := make(chan int)

		err := RespondJSON(w, http.StatusOK, data)
		assert.Error(t, err)
		// Status code is written before encoding error
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestRespondError(t *testing.T) {
	t.Run("Error without details", func(t *testing.T) {
		w := httptest.NewRecorder()
		message := "something went wrong"

		err := RespondError(w, http.StatusBadRequest, errors.New(message))
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, message, response["error"])
		assert.Nil(t, response["details"])
	})

	t.Run("Error with details", func(t *testing.T) {
		w := httptest.NewRecorder()
		message := "validation failed"
		details := map[string]string{"field": "required"}

		err := RespondError(w, http.StatusUnprocessableEntity, errors.New(message), details)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, message, response["error"])

		respDetails, ok := response["details"].(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "required", respDetails["field"])
	})
}
