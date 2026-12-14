package lms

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
	manager := identity.RequireRoles("superadmin", "operator", "guru")

	api.POST("/lms/teaching-assignments/:id/materials", h.addMaterial, authMw, manager)
	api.GET("/lms/teaching-assignments/:id/materials", h.listMaterials, authMw)
	api.POST("/lms/teaching-assignments/:id/assignments", h.addAssignment, authMw, manager)
	api.GET("/lms/teaching-assignments/:id/assignments", h.listAssignments, authMw)
	api.GET("/lms/assignments/:id/submissions", h.listSubmissions, authMw, manager)
	api.POST("/lms/assignments/:id/submit", h.submit, authMw)
	api.PATCH("/lms/submissions/:id/grade", h.grade, authMw, manager)
	api.GET("/lms/my-submissions", h.mySubmissions, authMw)
	api.POST("/lms/presign", h.presign, authMw)
	api.GET("/lms/attachment-url", h.attachmentURL, authMw)
	api.POST("/lms/teaching-assignments/:id/documents", h.addTeachingDoc, authMw, manager)
	api.GET("/lms/teaching-assignments/:id/documents", h.listTeachingDocs, authMw)
	api.DELETE("/lms/documents/:id", h.deleteTeachingDoc, authMw, manager)
}

type contentRequest struct {
	Title         string `json:"title"`
	Description   string `json:"description"`
	DueDate       string `json:"due_date"`
	AttachmentKey string `json:"attachment_key"`
}

func (h *Handler) addMaterial(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req contentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	material, err := h.service.AddMaterial(c.Request().Context(), claims.TenantID,
		c.Param("id"), req.Title, req.Description, req.AttachmentKey, claims.Subject)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"material": material})
}

func (h *Handler) listMaterials(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListMaterials(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) addAssignment(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req contentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	task, err := h.service.AddAssignment(c.Request().Context(), claims.TenantID,
		c.Param("id"), req.Title, req.Description, req.DueDate, req.AttachmentKey, claims.Subject)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"assignment": task})
}

func (h *Handler) listAssignments(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListAssignments(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type submitRequest struct {
	Note          string `json:"note"`
	AttachmentKey string `json:"attachment_key"`
}

func (h *Handler) submit(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req submitRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	studentID, err := h.service.StudentIDForUser(c.Request().Context(), claims.TenantID, claims.Subject)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "akun ini tidak tertaut ke siswa mana pun")
	}
	submission, err := h.service.SubmitAssignment(c.Request().Context(), claims.TenantID,
		c.Param("id"), studentID, req.Note, req.AttachmentKey)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"submission": submission})
}

func (h *Handler) listSubmissions(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListSubmissions(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type gradeRequest struct {
	Score    float64 `json:"score"`
	Feedback string  `json:"feedback"`
}

func (h *Handler) grade(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req gradeRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.GradeSubmission(c.Request().Context(), claims.TenantID,
		c.Param("id"), req.Score, req.Feedback, claims.Subject); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "submission not found")
		}
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "graded"})
}

func (h *Handler) mySubmissions(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	studentID, err := h.service.StudentIDForUser(c.Request().Context(), claims.TenantID, claims.Subject)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "akun ini tidak tertaut ke siswa mana pun")
	}
	items, err := h.service.MySubmissions(c.Request().Context(), claims.TenantID, studentID)
	if err != nil {
		// Surface the underlying cause; this endpoint is read-only.
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type presignRequest struct {
	Filename string `json:"filename"`
}

func (h *Handler) presign(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req presignRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	uploadURL, key, err := h.service.PresignUpload(c.Request().Context(), claims.TenantID, req.Filename)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"upload_url": uploadURL, "attachment_key": key})
}

func (h *Handler) attachmentURL(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	key := c.QueryParam("key")
	if key == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "key is required")
	}
	url, err := h.service.AttachmentURL(c.Request().Context(), claims.TenantID, key)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"url": url})
}

type teachingDocRequest struct {
	Kind          string `json:"kind"`
	Title         string `json:"title"`
	DocDate       string `json:"doc_date"`
	Content       string `json:"content"`
	AttachmentKey string `json:"attachment_key"`
}

func (h *Handler) addTeachingDoc(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req teachingDocRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	doc, err := h.service.AddTeachingDoc(c.Request().Context(), claims.TenantID, c.Param("id"),
		req.Kind, req.Title, req.DocDate, req.Content, req.AttachmentKey, claims.Subject)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"document": doc})
}

func (h *Handler) listTeachingDocs(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListTeachingDocs(c.Request().Context(), claims.TenantID,
		c.Param("id"), c.QueryParam("kind"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) deleteTeachingDoc(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	if err := h.service.DeleteTeachingDoc(c.Request().Context(), claims.TenantID, c.Param("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "document not found")
		}
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "deleted"})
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
