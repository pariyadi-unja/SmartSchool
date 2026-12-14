package bk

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
	// Catatan konseling sangat sensitif (UU PDP): hanya peran BK & superadmin.
	bkOnly := identity.RequireRoles("superadmin", "bk")
	// Poin boleh diinput guru/operator juga.
	pointWriter := identity.RequireRoles("superadmin", "bk", "operator", "guru")

	counseling := api.Group("/bk/counseling", authMw)
	counseling.POST("", h.createCounseling, bkOnly)
	counseling.GET("", h.listCounseling, bkOnly)

	points := api.Group("/bk/points", authMw)
	points.POST("", h.createPoint, pointWriter)
	points.GET("", h.listPoints)
	points.GET("/totals", h.pointTotals)
}

type counselingRequest struct {
	StudentID   string `json:"student_id"`
	SessionDate string `json:"session_date"`
	Category    string `json:"category"`
	Summary     string `json:"summary"`
	FollowUp    string `json:"follow_up"`
}

func (h *Handler) createCounseling(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req counselingRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	record, err := h.service.CreateCounseling(c.Request().Context(), claims.TenantID, CreateCounselingInput{
		StudentID:   req.StudentID,
		Counselor:   claims.Subject,
		SessionDate: req.SessionDate,
		Category:    req.Category,
		Summary:     req.Summary,
		FollowUp:    req.FollowUp,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"record": record})
}

func (h *Handler) listCounseling(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListCounseling(c.Request().Context(), claims.TenantID, c.QueryParam("student_id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type pointRequest struct {
	StudentID   string `json:"student_id"`
	Kind        string `json:"kind"`
	Category    string `json:"category"`
	Points      int    `json:"points"`
	Description string `json:"description"`
	EventDate   string `json:"event_date"`
}

func (h *Handler) createPoint(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req pointRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	record, err := h.service.CreatePoint(c.Request().Context(), claims.TenantID, CreatePointInput{
		StudentID:   req.StudentID,
		Kind:        req.Kind,
		Category:    req.Category,
		Points:      req.Points,
		Description: req.Description,
		EventDate:   req.EventDate,
		RecordedBy:  claims.Subject,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"record": record})
}

func (h *Handler) listPoints(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListPoints(c.Request().Context(), claims.TenantID, c.QueryParam("student_id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) pointTotals(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	studentID := c.QueryParam("student_id")
	if studentID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "student_id is required")
	}
	violations, rewards, err := h.service.PointTotals(c.Request().Context(), claims.TenantID, studentID)
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]int{"violations": violations, "rewards": rewards})
}

func badRequest(err error) error {
	if errors.Is(err, ErrNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	return echo.NewHTTPError(http.StatusBadRequest, err.Error())
}

func internalError(err error) error {
	return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
}
