package identity

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
	"github.com/smartschool-id/smartschool/backend/internal/platform/claimctx"
)

// klaim disimpan lewat platform/claimctx agar modul lain (audit) tidak import-cycle.

// AuthMiddleware validates the bearer token and stores claims in the context.
func AuthMiddleware(issuer *auth.TokenIssuer) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get(echo.HeaderAuthorization)
			if header == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
			}
			raw, ok := strings.CutPrefix(header, "Bearer ")
			if !ok || raw == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization scheme")
			}

			claims, err := issuer.ParseAccess(raw)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token")
			}
			claimctx.Set(c, claims)
			return next(c)
		}
	}
}

// RequireRoles allows the request only when the caller has at least one role.
func RequireRoles(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims, ok := c.Get(claimctx.Key).(*auth.AccessClaims)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing identity")
			}
			for _, granted := range claims.Roles {
				for _, wanted := range roles {
					if granted == wanted {
						return next(c)
					}
				}
			}
			return echo.NewHTTPError(http.StatusForbidden, "insufficient role")
		}
	}
}

func claimsFrom(c echo.Context) (*auth.AccessClaims, error) {
	claims, ok := c.Get(claimctx.Key).(*auth.AccessClaims)
	if !ok {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "missing identity")
	}
	return claims, nil
}

// ClaimsFrom returns the authenticated caller's claims for other modules.
func ClaimsFrom(c echo.Context) (*auth.AccessClaims, error) {
	return claimsFrom(c)
}
