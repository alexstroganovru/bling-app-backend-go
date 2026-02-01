# Slugify Package

A comprehensive Go package for generating and validating URL-friendly slugs with support for RFC 1123 subdomain standards.

## Features

- **Slug Generation**: Convert any string to a URL-friendly slug
- **Random Generation**: Generate random slugs when input is empty
- **Validation**: Validate slugs against RFC 1123 standards
- **Configurable Requirements**: Customize validation rules per domain/service
- **Reserved Slugs**: Define reserved slugs at service level
- **UUID Detection**: Prevent UUID-format slugs
- **Customizable Length**: Control random slug length

## Architecture

This package follows the **configuration over convention** pattern:

- **Package Level**: Provides low-level slug generation and configurable validation
- **Service Level**: Defines domain-specific requirements (e.g., workspace reserved slugs)
- **Default Requirements**: Minimal restrictions (length + format only)
- **No Global State**: All configuration passed via `Requirements` struct

This design allows different services to have different slug requirements without coupling them to package-level defaults.

## Installation

```go
import "blink-backend/pkg/slugify"
```

## Usage

### Generate Slugs

```go
// Basic usage
slug := slugify.Generate("My Workspace")
// Output: "my-workspace"

// With special characters
slug := slugify.Generate("Hello World!!!")
// Output: "hello-world"

// Empty input generates random slug (default 5 characters)
slug := slugify.Generate("")
// Output: "a3f5c" (random)

// Custom random length
slug := slugify.Generate("", 10)
// Output: "a3f5c2d8e1" (random, 10 chars)
```

### Validate Slugs

```go
// Valid slug (using defaults)
err := slugify.Validate("my-workspace")
// Returns: nil

// Invalid format
err := slugify.Validate("-invalid")
// Returns: ErrInvalidSlug

// Too short
err := slugify.Validate("a")
// Returns: ErrInvalidSlugLength

// Reserved
err := slugify.Validate("admin")
// Returns: ErrReservedSlug

// UUID format
err := slugify.Validate("550e8400-e29b-41d4-a716-446655440000")
// Returns: ErrSlugCannotBeUUID
```

### Custom Validation Requirements

```go
// Create custom requirements
requirements := slugify.Requirements{
    MinLength:     1,
    MaxLength:     100,
    ReservedSlugs: map[string]bool{
        "custom-reserved": true,
    },
    AllowUUID:     false,
}

// Validate with custom requirements
err := slugify.ValidateWithRequirements("my-slug", requirements)

// Or use defaults
requirements := slugify.DefaultRequirements()
requirements.AllowUUID = true // Modify as needed
```

### Reserved Slugs

```go
// Define reserved slugs at service level
workspaceRequirements := slugify.DefaultRequirements()
workspaceRequirements.ReservedSlugs = map[string]bool{
    "admin": true,
    "api":   true,
    "www":   true,
}

// Check if slug is reserved
if slugify.IsReservedWithRequirements("admin", workspaceRequirements) {
    // Handle reserved slug
}

// Validate with reserved slugs
err := slugify.ValidateWithRequirements("my-workspace", workspaceRequirements)
```

## Validation Rules

### Length Requirements
- Minimum: 2 characters
- Maximum: 63 characters

### Format Requirements
- Must start and end with alphanumeric character
- Can contain lowercase letters, numbers, and hyphens
- No consecutive hyphens
- Case-insensitive (normalized to lowercase)

### Restrictions
- Cannot be a UUID format (if `AllowUUID` is `false`)
- Cannot be in reserved list (if `ReservedSlugs` is specified)

**Note:** Default requirements have no reserved slugs. Reserved slugs should be defined at the service/domain level based on specific business requirements.

## API Reference

### Requirements Type

```go
type Requirements struct {
    MinLength     int                // Minimum slug length (default: 2)
    MaxLength     int                // Maximum slug length (default: 63)
    ReservedSlugs map[string]bool    // Reserved slugs map
    AllowUUID     bool               // Allow UUID format slugs (default: false)
}
```

### Functions

- `GenerateSlug(input string, length ...int) string` - Generate slug from input or random
- `GenerateRandomSlug(length int) string` - Generate random alphanumeric slug
- `ValidateSlug(slug string) error` - Validate using default requirements
- `ValidateSlugWithRequirements(slug string, requirements Requirements) error` - Validate with custom requirements
- `DefaultRequirements() Requirements` - Get default validation requirements
- `IsReserved(slug string) bool` - Check if slug is in default reserved list
- `IsReservedWithRequirements(slug string, requirements Requirements) bool` - Check with custom requirements

## Error Types

```go
var (
    ErrInvalidSlug        // Invalid slug format
    ErrReservedSlug       // Slug is reserved
    ErrSlugCannotBeUUID   // Slug matches UUID pattern
    ErrInvalidSlugLength  // Slug length is invalid (2-63 chars)
)
```

## Examples

### Service-Level Validation (Recommended)

```go
package workspaceservice

import "blink-backend/pkg/slugify"

// Define requirements at service level
func workspaceSlugRequirements() slugify.Requirements {
    return slugify.Requirements{
        MinLength:     2,
        MaxLength:     63,
        ReservedSlugs: map[string]bool{
            "admin": true,
            "api":   true,
            // ... other reserved slugs
        },
        AllowUUID:     false,
    }
}

// ValidateSlug validates workspace-specific slugs
func ValidateSlug(slug string) error {
    return slugify.ValidateWithRequirements(slug, workspaceSlugRequirements())
}

// Usage in service
func CreateWorkspace(name string) error {
    slug := slugify.Generate(name)
    
    if err := ValidateSlug(slug); err != nil {
        return fmt.Errorf("invalid slug: %w", err)
    }
    
    // Use slug...
    return nil
}
```

### URL Routing

```go
func GetBySlug(rawSlug string) (*Resource, error) {
    // Normalize input
    slug := slugify.Generate(rawSlug)
    
    // Validate
    if err := slugify.Validate(slug); err != nil {
        return nil, err
    }
    
    // Query database...
}
```

## Testing

Run tests with coverage:

```bash
go test -v -cover ./pkg/slugify/...
```

## Performance

Benchmarks on Apple M1:
- Generate (from text): ~500 ns/op
- Generate (random): ~1.2 µs/op
- Validate: ~200 ns/op

## Thread Safety

All functions are thread-safe except `AddReservedSlug()`, which should be called during initialization only.

## License

Internal package for Blink Backend project.
