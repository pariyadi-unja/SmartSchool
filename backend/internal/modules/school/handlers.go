package school

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/smartschool-id/smartschool/backend/internal/modules/identity"
	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

type Handler struct {
	service *Service
	issuer  *auth.TokenIssuer
}

func NewHandler(service *Service, issuer *auth.TokenIssuer) *Handler {
	return &Handler{service: service, issuer: issuer}
}

func RegisterRoutes(api *echo.Group, h *Handler) {
	authMw := identity.AuthMiddleware(h.issuer)
	manager := identity.RequireRoles("superadmin", "operator")

	profile := api.Group("/school/profile", authMw)
	profile.GET("", h.get)
	profile.PUT("", h.update, manager)
}

type updateRequest struct {
	Name              string   `json:"name"`
	NPSN              string   `json:"npsn"`
	Address           string   `json:"address"`
	Latitude          *float64 `json:"latitude"`
	Longitude         *float64 `json:"longitude"`
	AttendanceRadiusM int      `json:"attendance_radius_m"`
}

func (h *Handler) get(c echo.Context) error {
	profile, err := h.service.GetProfile(c.Request().Context(), tenantID(c))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "school profile not found")
		}
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"profile": profile})
}

func (h *Handler) update(c echo.Context) error {
	var req updateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	profile, err := h.service.UpdateProfile(c.Request().Context(), tenantID(c), UpdateProfileInput{
		Name:              req.Name,
		NPSN:              req.NPSN,
		Address:           req.Address,
		Latitude:          req.Latitude,
		Longitude:         req.Longitude,
		AttendanceRadiusM: req.AttendanceRadiusM,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"profile": profile})
}

func tenantID(c echo.Context) string {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return ""
	}
	return claims.TenantID
}

func internalError(err error) error {
	return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
}
