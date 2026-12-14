package identity

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/smartschool-id/smartschool/backend/internal/modules/audit"
	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
	"github.com/smartschool-id/smartschool/backend/internal/platform/claimctx"
)

type Handler struct {
	service   *Service
	audit     *audit.Service
	issuer    *auth.TokenIssuer
	tenantSlug string
}

func NewHandler(service *Service, auditSvc *audit.Service, issuer *auth.TokenIssuer, tenantSlug string) *Handler {
	return &Handler{service: service, audit: auditSvc, issuer: issuer, tenantSlug: tenantSlug}
}

// RegisterRoutes mounts auth and user management endpoints on the API group.
func RegisterRoutes(api *echo.Group, h *Handler) {
	authGroup := api.Group("/auth")
	authGroup.POST("/login", h.login)
	authGroup.POST("/refresh", h.refresh)
	authGroup.POST("/logout", h.logout, AuthMiddleware(h.issuer))
	authGroup.GET("/me", h.me, AuthMiddleware(h.issuer))
	authGroup.PATCH("/password", h.changePassword, AuthMiddleware(h.issuer))

	users := api.Group("/users", AuthMiddleware(h.issuer), RequireRoles("superadmin", "operator"))
	users.GET("", h.listUsers)
	users.POST("", h.createUser)
	users.PATCH("/:id/status", h.changeUserStatus)
	users.POST("/:id/reset-password", h.resetPassword)
	users.PUT("/:id/roles", h.setUserRoles, RequireRoles("superadmin"))

	api.GET("/roles", h.listRoles, AuthMiddleware(h.issuer), RequireRoles("superadmin", "operator"))
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) login(c echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "username and password are required")
	}

	ip := c.RealIP()
	session, user, err := h.service.Login(c.Request().Context(), h.tenantSlug, req.Username, req.Password, ip)
	if err != nil {
		switch {
		case errors.Is(err, ErrTooManyAttempts):
			return echo.NewHTTPError(http.StatusTooManyRequests, "too many failed attempts, try again later")
		case errors.Is(err, ErrInvalidCredentials):
			if tenantID := h.tenantIDForAudit(c); tenantID != "" {
				h.audit.Record(c.Request().Context(), audit.Entry{
					TenantID:   tenantID,
					Action:     "login_failed",
					EntityType: "user",
					RequestID:  requestID(c),
					IPAddress:  &ip,
					Changes:    audit.MapString("identifier", req.Username),
				})
			}
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "login failed")
		}
	}

	h.recordUserAudit(c, user.ID, "login_success", user.Username)
	return c.JSON(http.StatusOK, map[string]any{"session": session, "user": user})
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) refresh(c echo.Context) error {
	var req refreshRequest
	if err := c.Bind(&req); err != nil || req.RefreshToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "refresh_token is required")
	}

	session, user, err := h.service.Refresh(c.Request().Context(), h.tenantSlug, req.RefreshToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid refresh token")
	}
	return c.JSON(http.StatusOK, map[string]any{"session": session, "user": user})
}

func (h *Handler) logout(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	var req refreshRequest
	_ = c.Bind(&req)
	if err := h.service.Logout(c.Request().Context(), claims.TenantID, claims.Subject, req.RefreshToken); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "logout failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "logged_out"})
}

func (h *Handler) me(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetUser(c.Request().Context(), claims.TenantID, claims.Subject)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "user not found")
	}
	return c.JSON(http.StatusOK, map[string]any{"user": user})
}

type changePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (h *Handler) changePassword(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	var req changePasswordRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.ChangePassword(c.Request().Context(), claims.TenantID, claims.Subject, req.OldPassword, req.NewPassword); err != nil {
		switch {
		case errors.Is(err, ErrWrongPassword):
			return echo.NewHTTPError(http.StatusBadRequest, "old password is incorrect")
		default:
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
	}

	h.recordUserAudit(c, claims.Subject, "password_changed", claims.Subject)
	return c.JSON(http.StatusOK, map[string]string{"status": "password_changed"})
}

func (h *Handler) listUsers(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	limit := queryInt(c, "limit", 50)
	offset := queryInt(c, "offset", 0)

	result, err := h.service.ListUsers(c.Request().Context(), claims.TenantID, limit, offset)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "list users failed")
	}
	return c.JSON(http.StatusOK, result)
}

type createUserRequest struct {
	Username    string   `json:"username"`
	Email       *string  `json:"email"`
	DisplayName string   `json:"display_name"`
	Password    string   `json:"password"`
	Roles       []string `json:"roles"`
}

func (h *Handler) createUser(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	var req createUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	user, err := h.service.CreateUser(c.Request().Context(), claims.TenantID, CreateUserInput{
		Username:    req.Username,
		Email:       req.Email,
		DisplayName: req.DisplayName,
		Password:    req.Password,
		Roles:       req.Roles,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	h.recordUserAudit(c, user.ID, "user_created", req.Username)
	return c.JSON(http.StatusCreated, map[string]any{"user": user})
}

type changeStatusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) changeUserStatus(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	var req changeStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	id := c.Param("id")
	if err := h.service.ChangeUserStatus(c.Request().Context(), claims.TenantID, id, req.Status, claims.Subject); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	h.recordUserAudit(c, id, "user_status_changed", req.Status)
	return c.JSON(http.StatusOK, map[string]string{"status": req.Status})
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

func (h *Handler) resetPassword(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	var req resetPasswordRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	id := c.Param("id")
	if err := h.service.ResetUserPassword(c.Request().Context(), claims.TenantID, id, req.NewPassword); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	h.recordUserAudit(c, id, "password_reset", id)
	return c.JSON(http.StatusOK, map[string]string{"status": "password_reset"})
}

type setRolesRequest struct {
	Roles []string `json:"roles"`
}

func (h *Handler) setUserRoles(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	var req setRolesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.service.SetUserRoles(c.Request().Context(), claims.TenantID,
		c.Param("id"), claims.Subject, req.Roles); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	h.recordUserAudit(c, c.Param("id"), "user_roles_changed", strings.Join(req.Roles, ", "))
	return c.JSON(http.StatusOK, map[string]any{"roles": req.Roles})
}

func (h *Handler) listRoles(c echo.Context) error {
	claims, err := claimsFrom(c)
	if err != nil {
		return err
	}

	roles, err := h.service.ListRoles(c.Request().Context(), claims.TenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": roles})
}

func (h *Handler) recordUserAudit(c echo.Context, userID, action, detail string) {
	tenantID := h.tenantIDForAudit(c)
	if tenantID == "" {
		return
	}

	var actor *string
	if claims, ok := c.Get(claimctx.Key).(*auth.AccessClaims); ok {
		subject := claims.Subject
		actor = &subject
		if claims.TenantID != "" {
			tenantID = claims.TenantID
		}
	}

	ip := c.RealIP()
	h.audit.Record(c.Request().Context(), audit.Entry{
		TenantID:    tenantID,
		ActorUserID: actor,
		Action:      action,
		EntityType:  "user",
		EntityID:    &userID,
		RequestID:   requestID(c),
		IPAddress:   &ip,
		Changes:     audit.MapString("detail", detail),
	})
}

// tenantIDForAudit resolves the default tenant for events that happen before
// an authenticated claim exists (for example failed logins).
func (h *Handler) tenantIDForAudit(c echo.Context) string {
	tenant, err := h.service.DefaultTenant(c.Request().Context(), h.tenantSlug)
	if err != nil {
		return ""
	}
	return tenant.ID
}

func requestID(c echo.Context) string {
	if id, ok := c.Get(echo.HeaderXRequestID).(string); ok {
		return id
	}
	return ""
}

func queryInt(c echo.Context, name string, fallback int) int {
	raw := c.QueryParam(name)
	if raw == "" {
		return fallback
	}
	value := 0
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return fallback
		}
		value = value*10 + int(ch-'0')
	}
	return value
}
