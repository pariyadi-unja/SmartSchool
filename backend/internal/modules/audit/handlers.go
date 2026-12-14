package audit

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/smartschool-id/smartschool/backend/internal/platform/claimctx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List is mounted by httpserver with superadmin-only middleware.
func (h *Handler) List(c echo.Context) error {
	claims, err := claimctx.ClaimsFrom(c)
	if err != nil {
		return err
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	result, err := h.service.List(c.Request().Context(), claims.TenantID,
		c.QueryParam("action"), c.QueryParam("entity_type"), limit, offset)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, result)
}
