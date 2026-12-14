// Package claimctx menyimpan dan membaca klaim akses pada context echo,
// agar modul lain tidak perlu saling mengimpor hanya untuk mengambil identitas.
package claimctx

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

const Key = "identity.claims"

// Set stores the claims on the echo context.
func Set(c echo.Context, claims *auth.AccessClaims) {
	c.Set(Key, claims)
}

// ClaimsFrom returns the authenticated caller's claims.
func ClaimsFrom(c echo.Context) (*auth.AccessClaims, error) {
	claims, ok := c.Get(Key).(*auth.AccessClaims)
	if !ok {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "missing identity")
	}
	return claims, nil
}
