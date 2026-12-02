package entity

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewProjectID(t *testing.T) {
	id1 := NewProjectID()
	id2 := NewProjectID()

	assert.NotEqual(t, id1, id2, "two new IDs should be different")
	assert.NotEqual(t, ProjectID(uuid.Nil), id1, "new ID should not be nil UUID")
}

func TestProjectID_String(t *testing.T) {
	uid := uuid.New()
	id := ProjectID(uid)

	assert.Equal(t, uid.String(), id.String())
}

func TestProjectID_NilString(t *testing.T) {
	id := ProjectID(uuid.Nil)
	assert.Equal(t, uuid.Nil.String(), id.String())
}

func TestProjectStatus_Values(t *testing.T) {
	tests := []struct {
		name  string
		value ProjectStatus
		valid bool
	}{
		// Valid values
		{"active status", ProjectStatusActive, true},
		{"pause status", ProjectStatusPause, true},
		{"stop status", ProjectStatusStop, true},
		{"ban status", ProjectStatusBan, true},

		// Invalid values
		{"empty", ProjectStatus(""), false},
		{"lowercase active", ProjectStatus("active"), false},
		{"unknown", ProjectStatus("UNKNOWN"), false},
		{"archived (not in DBML)", ProjectStatus("ARCHIVED"), false},
	}

	validValues := map[ProjectStatus]bool{
		ProjectStatusActive: true,
		ProjectStatusPause:  true,
		ProjectStatusStop:   true,
		ProjectStatusBan:    true,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := validValues[tt.value]
			assert.Equal(t, tt.valid, ok)
		})
	}
}
