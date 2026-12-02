package projectservice

import (
	"strings"
	"testing"

	"blink-backend/internal/entity"
)

func BenchmarkValidateName_Valid(b *testing.B) {
	valid := "My Project Name"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateName(valid)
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

func BenchmarkValidateSlug_Valid(b *testing.B) {
	slug := "valid-project-slug"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateSlug(slug)
	}
}

func BenchmarkValidateSlug_Invalid(b *testing.B) {
	slug := "Invalid Project Slug!"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateSlug(slug)
	}
}

func BenchmarkValidateSlug_TooShort(b *testing.B) {
	slug := "a"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateSlug(slug)
	}
}

func BenchmarkValidateSlug_UUID(b *testing.B) {
	slug := "550e8400-e29b-41d4-a716-446655440000"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateSlug(slug)
	}
}

func BenchmarkValidateStatus_Valid(b *testing.B) {
	status := entity.ProjectStatusActive
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateStatus(status)
	}
}

func BenchmarkValidateStatus_Invalid(b *testing.B) {
	status := entity.ProjectStatus("INVALID")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateStatus(status)
	}
}

func BenchmarkValidateStatus_AllStatuses(b *testing.B) {
	statuses := []entity.ProjectStatus{
		entity.ProjectStatusActive,
		entity.ProjectStatusPause,
		entity.ProjectStatusStop,
		entity.ProjectStatusBan,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, s := range statuses {
			_ = ValidateStatus(s)
		}
	}
}
