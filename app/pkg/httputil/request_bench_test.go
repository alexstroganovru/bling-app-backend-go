package httputil

import (
	"bytes"
	"net/http/httptest"
	"testing"
)

func BenchmarkDecodeJSON(b *testing.B) {
	body := []byte(`{"name": "test", "value": 123, "active": true}`)
	type TestStruct struct {
		Name   string `json:"name"`
		Value  int    `json:"value"`
		Active bool   `json:"active"`
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
		var v TestStruct
		if err := DecodeJSON(req, &v); err != nil {
			b.Fatal(err)
		}
	}
}
