package httputil

import (
	"errors"
	"net/http/httptest"
	"testing"
)

type benchmarkResponse struct {
	Message string `json:"message"`
	Data    int    `json:"data"`
}

func BenchmarkRespondJSON(b *testing.B) {
	data := benchmarkResponse{
		Message: "success",
		Data:    12345,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		_ = RespondJSON(w, 200, data)
	}
}

func BenchmarkRespondJSON_LargePayload(b *testing.B) {
	// Simulate a larger response payload
	data := make([]benchmarkResponse, 100)
	for i := range data {
		data[i] = benchmarkResponse{
			Message: "This is a longer message to simulate real-world payload sizes",
			Data:    i,
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		_ = RespondJSON(w, 200, data)
	}
}

func BenchmarkRespondError(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		_ = RespondError(w, 400, errors.New("validation failed"))
	}
}

func BenchmarkRespondError_WithDetails(b *testing.B) {
	details := map[string]string{
		"field1": "error message 1",
		"field2": "error message 2",
		"field3": "error message 3",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		_ = RespondError(w, 422, errors.New("validation failed"), details)
	}
}
