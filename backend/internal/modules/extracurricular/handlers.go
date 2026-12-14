package extracurricular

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

	group := api.Group("/extracurriculars", authMw)
	group.GET("", h.list)
	group.POST("", h.create, manager)
	group.GET("/:id/members", h.listMembers)
	group.POST("/:id/members", h.addMember, manager)
	group.DELETE("/:id/members/:studentId", h.removeMember, manager)
	group.POST("/:id/attendance", h.recordAttendance, manager)
	group.GET("/:id/attendance", h.listAttendance)
}

type createRequest struct {
	Name           string `json:"name"`
	CoachTeacherID string `json:"coach_teacher_id"`
	ScheduleNote   string `json:"schedule_note"`
}

func (h *Handler) create(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req createRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	item, err := h.service.Create(c.Request().Context(), claims.TenantID, req.Name, req.CoachTeacherID, req.ScheduleNote)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"extracurricular": item})
}

func (h *Handler) list(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.List(c.Request().Context(), claims.TenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type memberRequest struct {
	StudentID string `json:"student_id"`
}

func (h *Handler) addMember(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req memberRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.AddMember(c.Request().Context(), claims.TenantID, c.Param("id"), req.StudentID); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]string{"status": "member_added"})
}

func (h *Handler) removeMember(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	if err := h.service.RemoveMember(c.Request().Context(), claims.TenantID, c.Param("id"), c.Param("studentId")); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "member not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "member_removed"})
}

func (h *Handler) listMembers(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListMembers(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type attendanceRequest struct {
	MeetingDate string  `json:"meeting_date"`
	Entries     []Entry `json:"entries"`
}

func (h *Handler) recordAttendance(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req attendanceRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	set, err := h.service.RecordAttendance(c.Request().Context(), claims.TenantID,
		c.Param("id"), req.MeetingDate, claims.Subject, req.Entries)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]int{"records": set})
}

func (h *Handler) listAttendance(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListAttendance(c.Request().Context(), claims.TenantID,
		c.Param("id"), c.QueryParam("month"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}
