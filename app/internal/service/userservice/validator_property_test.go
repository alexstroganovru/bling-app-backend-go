package userservice

import (
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestUsernameValidationProperty(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: Generated valid usernames should always pass
	// Valid chars: a-z, A-Z, 0-9, _, -
	validChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

	properties.Property("valid usernames always pass", prop.ForAll(
		func(username string) bool {
			err := ValidateUsername(username)
			return err == nil
		},
		gen.SliceOf(gen.OneConstOf(stringToInterfaceSlice(strings.Split(validChars, ""))...)).
			Map(func(chars []string) string {
				var sb strings.Builder
				for _, c := range chars {
					sb.WriteString(c)
				}
				return sb.String()
			}).
			SuchThat(func(s string) bool {
				return len(s) >= 3 && len(s) <= 50
			}),
	))

	// Property: Usernames < 3 chars should always fail
	// Property: Usernames < 3 chars should always fail
	properties.Property("short usernames always fail", prop.ForAll(
		func(username string) bool {
			err := ValidateUsername(username)
			return err != nil && strings.Contains(err.Error(), "at least 3 characters")
		},
		gen.IntRange(0, 2).Map(func(n int) string {
			return strings.Repeat("a", n)
		}),
	))

	// Property: Usernames > 50 chars should always fail
	// Property: Usernames > 50 chars should always fail
	properties.Property("long usernames always fail", prop.ForAll(
		func(username string) bool {
			err := ValidateUsername(username)
			return err != nil && strings.Contains(err.Error(), "exceed 50 characters")
		},
		gen.AlphaString().Map(func(s string) string {
			if len(s) < 51 {
				return s + strings.Repeat("a", 51-len(s))
			}
			return s
		}),
	))

	// Property: Usernames with invalid characters should fail
	// We'll inject at least one invalid character
	invalidChars := "@!#$%^&*()+={}[]|\\:;\"'<>,.?/~` "
	properties.Property("usernames with invalid chars fail", prop.ForAll(
		func(validPart string, invalidChar string) bool {
			// Construct username with at least one invalid char
			// Ensure length is valid so we don't fail on length check
			username := validPart + invalidChar
			if len(username) < 3 {
				username += "abc"
			}
			// We ensured validPart is short enough so username won't exceed 50

			err := ValidateUsername(username)
			return err != nil && strings.Contains(err.Error(), "only contain letters")
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) <= 49
		}),
		gen.OneConstOf(stringToInterfaceSlice(strings.Split(invalidChars, ""))...),
	))

	properties.TestingRun(t)
}

func stringToInterfaceSlice(s []string) []interface{} {
	res := make([]interface{}, len(s))
	for i, v := range s {
		res[i] = v
	}
	return res
}
