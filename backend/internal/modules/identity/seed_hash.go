package identity

import "github.com/smartschool-id/smartschool/backend/internal/platform/auth"

// hashForSeed hashes the seed password; split out for testability.
func hashForSeed(password string) (string, error) {
	return auth.HashPassword(password)
}
