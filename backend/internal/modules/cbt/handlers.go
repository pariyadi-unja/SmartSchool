package cbt

import (
	"encoding/json"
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

	api.POST("/cbt/teaching-assignments/:id/exams", h.createExam, authMw, manager)
	api.GET("/cbt/teaching-assignments/:id/exams", h.listExams, authMw)
	api.POST("/cbt/exams/:id/publish", h.publishExam, authMw, manager)
	api.POST("/cbt/exams/:id/questions", h.addQuestion, authMw, manager)
	api.DELETE("/cbt/questions/:id", h.deleteQuestion, authMw, manager)
	api.GET("/cbt/exams/:id/questions", h.listQuestionsAdmin, authMw, manager)
	api.GET("/cbt/exams/:id/participants", h.participants, authMw, manager)
	api.POST("/cbt/exams/:id/participants/:pid/grade", h.gradeEssays, authMw, manager)

	api.GET("/cbt/my-exams", h.myExams, authMw)
	api.POST("/cbt/exams/:id/start", h.startExam, authMw)
	api.POST("/cbt/exams/:id/submit", h.submitExam, authMw)
}

type examRequest struct {
	Title           string `json:"title"`
	StartsAt        string `json:"starts_at"`
	EndsAt          string `json:"ends_at"`
	DurationMinutes int    `json:"duration_minutes"`
}

func (h *Handler) createExam(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req examRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	exam, err := h.service.CreateExam(c.Request().Context(), claims.TenantID, c.Param("id"), claims.Subject, CreateExamInput{
		Title:           req.Title,
		StartsAt:        req.StartsAt,
		EndsAt:          req.EndsAt,
		DurationMinutes: req.DurationMinutes,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"exam": exam})
}

func (h *Handler) listExams(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListExams(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type publishRequest struct {
	Published bool `json:"published"`
}

func (h *Handler) publishExam(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req publishRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.PublishExam(c.Request().Context(), claims.TenantID, c.Param("id"), req.Published); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "exam not found")
		}
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "updated"})
}

type questionRequest struct {
	Kind      string   `json:"kind"`
	Question  string   `json:"question"`
	Options   []string `json:"options"`
	AnswerKey string   `json:"answer_key"`
	Points    float64  `json:"points"`
}

func (h *Handler) addQuestion(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req questionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	question, err := h.service.AddQuestion(c.Request().Context(), claims.TenantID, c.Param("id"), AddQuestionInput{
		Kind:      req.Kind,
		Question:  req.Question,
		Options:   req.Options,
		AnswerKey: req.AnswerKey,
		Points:    req.Points,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"question": question})
}

func (h *Handler) deleteQuestion(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	if err := h.service.DeleteQuestion(c.Request().Context(), claims.TenantID, c.Param("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "question not found")
		}
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) listQuestionsAdmin(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.listQuestions(c.Request().Context(), claims.TenantID, c.Param("id"), true)
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) participants(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ExamParticipants(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type gradeEssaysRequest struct {
	Scores map[string]float64 `json:"scores"`
}

func (h *Handler) gradeEssays(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req gradeEssaysRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	exam, err := h.service.GradeEssays(c.Request().Context(), claims.TenantID, c.Param("id"), c.Param("pid"), req.Scores)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "participant not found")
		}
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"exam": exam})
}

func (h *Handler) myExams(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	studentID, err := h.service.StudentIDForUser(c.Request().Context(), claims.TenantID, claims.Subject)
	if err != nil {
		return badRequest(err)
	}
	items, err := h.service.MyExams(c.Request().Context(), claims.TenantID, studentID)
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) startExam(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	studentID, err := h.service.StudentIDForUser(c.Request().Context(), claims.TenantID, claims.Subject)
	if err != nil {
		return badRequest(err)
	}
	exam, questions, err := h.service.StartExam(c.Request().Context(), claims.TenantID, c.Param("id"), studentID)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"exam": exam, "questions": questions})
}

type submitRequest struct {
	Answers map[string]string `json:"answers"`
}

func (h *Handler) submitExam(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	studentID, err := h.service.StudentIDForUser(c.Request().Context(), claims.TenantID, claims.Subject)
	if err != nil {
		return badRequest(err)
	}
	var req submitRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if req.Answers == nil {
		req.Answers = map[string]string{}
	}
	payload, err := json.Marshal(req.Answers)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid answers payload")
	}
	exam, err := h.service.SubmitExam(c.Request().Context(), claims.TenantID, c.Param("id"), studentID, payload)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"exam": exam})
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
