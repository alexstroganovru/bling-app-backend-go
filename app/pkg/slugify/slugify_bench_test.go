package slugify

import "testing"

// BenchmarkGenerate benchmarks slug generation
func BenchmarkGenerate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GenerateSlug("My Test Workspace")
	}
}

// BenchmarkGenerateRandom benchmarks random slug generation
func BenchmarkGenerateRandom(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GenerateSlug("")
	}
}

// BenchmarkValidateSlug benchmarks slug validation
func BenchmarkValidateSlug(b *testing.B) {
	slug := "my-test-workspace"
	for i := 0; i < b.N; i++ {
		_ = ValidateSlug(slug)
	}
}
