package userservice

import (
	"strings"
	"testing"

	"blink-backend/pkg/password"
)

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid username",
			input:   "valid_user-123",
			wantErr: false,
		},
		{
			name:    "valid username min length",
			input:   "abc",
			wantErr: false,
		},
		{
			name:    "valid username max length",
			input:   strings.Repeat("a", 50),
			wantErr: false,
		},
		{
			name:    "invalid username too short",
			input:   "ab",
			wantErr: true,
		},
		{
			name:    "invalid username too long",
			input:   strings.Repeat("a", 51),
			wantErr: true,
		},
		{
			name:    "invalid username invalid characters",
			input:   "user@name",
			wantErr: true,
		},
		{
			name:    "invalid username space",
			input:   "user name",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateUsername(tt.input); (err != nil) != tt.wantErr {
				t.Errorf("ValidateUsername() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{
			name:    "valid password",
			input:   "Password123",
			wantErr: nil,
		},
		{
			name:    "invalid password too short",
			input:   "Pass1",
			wantErr: password.ErrPasswordTooShort,
		},
		{
			name:    "invalid password no uppercase",
			input:   "password123",
			wantErr: password.ErrPasswordNoUppercase,
		},
		{
			name:    "invalid password no lowercase",
			input:   "PASSWORD123",
			wantErr: password.ErrPasswordNoLowercase,
		},
		{
			name:    "invalid password no number",
			input:   "Password",
			wantErr: password.ErrPasswordNoNumber,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.input)
			if tt.wantErr == nil {
				if err != nil {
					t.Errorf("ValidatePassword() error = %v, wantErr %v", err, tt.wantErr)
				}
			} else {
				if err != tt.wantErr {
					t.Errorf("ValidatePassword() error = %v, wantErr %v", err, tt.wantErr)
				}
			}
		})
	}
}
