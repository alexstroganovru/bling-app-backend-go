package httputil

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDecodeJSON(t *testing.T) {
	type TestStruct struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{
			name:    "Valid JSON",
			body:    `{"name": "test"}`,
			wantErr: false,
		},
		{
			name:    "Invalid JSON",
			body:    `{"name": "test"`,
			wantErr: true,
		},
		{
			name:    "Empty Body",
			body:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(tt.body))
			if tt.body == "" {
				req.Body = nil
			}

			var v TestStruct
			err := DecodeJSON(req, &v)
			if (err != nil) != tt.wantErr {
				t.Errorf("DecodeJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
