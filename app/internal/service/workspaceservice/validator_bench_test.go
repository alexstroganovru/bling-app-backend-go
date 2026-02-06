package workspaceservice

import (
	"strings"
	"testing"

	"blink-backend/internal/entity"
)

func BenchmarkValidateName_Valid(b *testing.B) {
	name := "My Workspace Name"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateName(name)
	}
}

func BenchmarkValidateName_Invalid_Empty(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateName("")
	}
}

func BenchmarkValidateName_Invalid_TooLong(b *testing.B) {
	long := strings.Repeat("a", 300)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateName(long)
	}
}

func BenchmarkValidateSlug(b *testing.B) {
	validSlug := "valid-workspace-slug"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateSlug(validSlug)
	}
}

func BenchmarkValidateSlug_Invalid(b *testing.B) {
	invalidSlug := "Invalid Workspace Slug!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateSlug(invalidSlug)
	}
}

func BenchmarkValidateSlug_Reserved(b *testing.B) {
	reservedSlug := "admin"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateSlug(reservedSlug)
	}
}

func BenchmarkValidateStatus_Valid(b *testing.B) {
	status := entity.WorkspaceStatusActive

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateStatus(status)
	}
}

func BenchmarkValidateStatus_Invalid(b *testing.B) {
	status := entity.WorkspaceStatus("INVALID")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateStatus(status)
	}
}

func BenchmarkValidateStatus_AllStatuses(b *testing.B) {
	statuses := []entity.WorkspaceStatus{
		entity.WorkspaceStatusActive,
		entity.WorkspaceStatusPause,
		entity.WorkspaceStatusStop,
		entity.WorkspaceStatusBan,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, s := range statuses {
			_ = ValidateStatus(s)
		}
	}
}
