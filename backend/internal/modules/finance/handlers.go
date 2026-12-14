package finance

import (
	"errors"
	"net/http"
	"strconv"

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
	manager := identity.RequireRoles("superadmin", "operator", "bendahara")

	invoices := api.Group("/invoices", authMw)
	invoices.POST("", h.createInvoices, manager)
	invoices.GET("", h.listInvoices)
	invoices.POST("/:id/payments", h.recordPayment, manager)
	invoices.GET("/:id/payments", h.listPayments)
}

type createInvoicesRequest struct {
	ClassGroupID string   `json:"class_group_id"`
	StudentIDs   []string `json:"student_ids"`
	Title        string   `json:"title"`
	Amount       float64  `json:"amount"`
	DueDate      string   `json:"due_date"`
}

func (h *Handler) createInvoices(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req createInvoicesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	count, err := h.service.CreateInvoices(c.Request().Context(), claims.TenantID, CreateInvoiceInput{
		ClassGroupID: req.ClassGroupID,
		StudentIDs:   req.StudentIDs,
		Title:        req.Title,
		Amount:       req.Amount,
		DueDate:      req.DueDate,
		UserID:       claims.Subject,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]int{"invoices": count})
}

func (h *Handler) listInvoices(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	items, err := h.service.ListInvoices(c.Request().Context(), claims.TenantID,
		c.QueryParam("student_id"), c.QueryParam("status"), limit, offset)
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type paymentRequest struct {
	Amount    float64 `json:"amount"`
	Method    string  `json:"method"`
	Reference string  `json:"reference"`
}

func (h *Handler) recordPayment(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req paymentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	payment, err := h.service.RecordPayment(c.Request().Context(), claims.TenantID, RecordPaymentInput{
		InvoiceID: c.Param("id"),
		Amount:    req.Amount,
		Method:    req.Method,
		Reference: req.Reference,
		UserID:    claims.Subject,
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "invoice not found")
		}
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"payment": payment})
}

func (h *Handler) listPayments(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListPayments(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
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
