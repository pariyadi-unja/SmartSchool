package ppdb

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"

	"github.com/smartschool-id/smartschool/backend/internal/modules/identity"
	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

type Handler struct {
	service    *Service
	issuer     *auth.TokenIssuer
	redis      *redis.Client
	tenantSlug string
}

func NewHandler(service *Service, issuer *auth.TokenIssuer, redisClient *redis.Client) *Handler {
	return &Handler{service: service, issuer: issuer, redis: redisClient}
}

// RegisterPublicRoutes mounts the anonymous PPDB endpoints on the root echo.
func RegisterPublicRoutes(e *echo.Echo, h *Handler, defaultTenantSlug string) {
	h.tenantSlug = defaultTenantSlug
	public := e.Group("/api/v1/ppdb")
	public.POST("/register", h.register)
	public.GET("/status", h.checkStatus)
}

type registerRequest struct {
	FullName       string `json:"full_name"`
	NISN           string `json:"nisn"`
	BirthDate      string `json:"birth_date"`
	Gender         string `json:"gender"`
	PreviousSchool string `json:"previous_school"`
	ParentName     string `json:"parent_name"`
	Phone          string `json:"phone"`
	Address        string `json:"address"`
	TargetGrade    int    `json:"target_grade"`
}

func (h *Handler) register(c echo.Context) error {
	var req registerRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Simple anti-spam: max 5 registrations per IP per hour.
	ip := c.RealIP()
	key := "ppdb:reg:" + ip
	count, _ := h.redis.Incr(c.Request().Context(), key).Result()
	if count == 1 {
		h.redis.Expire(c.Request().Context(), key, time.Hour)
	}
	if count > 5 {
		return echo.NewHTTPError(http.StatusTooManyRequests, "terlalu banyak pendaftaran dari IP ini")
	}

	tenant, err := h.service.DefaultTenant(c.Request().Context(), h.tenantSlug)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	registrant, err := h.service.Register(c.Request().Context(), tenant.ID, RegisterInput{
		FullName:       req.FullName,
		NISN:           req.NISN,
		BirthDate:      req.BirthDate,
		Gender:         req.Gender,
		PreviousSchool: req.PreviousSchool,
		ParentName:     req.ParentName,
		Phone:          req.Phone,
		Address:        req.Address,
		TargetGrade:    req.TargetGrade,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"registrant": registrant})
}

func (h *Handler) checkStatus(c echo.Context) error {
	regNumber := c.QueryParam("registration_number")
	phone := c.QueryParam("phone")
	if regNumber == "" || phone == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "registration_number and phone are required")
	}
	tenant, err := h.service.DefaultTenant(c.Request().Context(), h.tenantSlug)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	registrant, err := h.service.CheckStatus(c.Request().Context(), tenant.ID, regNumber, phone)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"registrant": registrant})
}

type setStatusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) setStatus(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req setStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.SetStatus(c.Request().Context(), claims.TenantID, c.Param("id"), req.Status); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "registrant not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"status": req.Status})
}

func (h *Handler) list(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.List(c.Request().Context(), claims.TenantID, c.QueryParam("status"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type onboardRequest struct {
	UserID string `json:"user_id"`
}

func (h *Handler) onboard(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	_ = claims
	var req onboardRequest
	_ = c.Bind(&req)
	registrant, err := h.service.OnboardDaftarUlang(c.Request().Context(), claims.TenantID, c.Param("id"), claims.Subject)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "registrant not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"registrant": registrant})
}

// RegisterAdminRoutes mounts the authenticated PPDB admin endpoints.
func RegisterAdminRoutes(api *echo.Group, h *Handler) {
	admin := api.Group("/ppdb", identity.AuthMiddleware(h.issuer),
		identity.RequireRoles("superadmin", "operator"))
	admin.GET("", h.list)
	admin.PATCH("/:id/status", h.setStatus)
	admin.POST("/:id/onboard", h.onboard)
	admin.GET("/quotas", h.listQuotas)
	admin.PUT("/quotas", h.setQuota)
	admin.POST("/run-selection", h.runSelection)
}

func (h *Handler) listQuotas(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListQuotas(c.Request().Context(), claims.TenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type quotaRequest struct {
	TargetGrade int `json:"target_grade"`
	Quota       int `json:"quota"`
}

func (h *Handler) setQuota(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req quotaRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.SetQuota(c.Request().Context(), claims.TenantID, req.TargetGrade, req.Quota); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "saved"})
}

type selectionRequest struct {
	TargetGrade int `json:"target_grade"`
}

func (h *Handler) runSelection(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req selectionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	result, err := h.service.RunSelection(c.Request().Context(), claims.TenantID, req.TargetGrade)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"selection": result})
}
