package people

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

// RegisterRoutes mounts people endpoints. Writes are operator/superadmin only.
func RegisterRoutes(api *echo.Group, h *Handler) {
	authMw := identity.AuthMiddleware(h.issuer)
	manager := identity.RequireRoles("superadmin", "operator")

	students := api.Group("/students", authMw)
	students.POST("", h.createStudent, manager)
	students.GET("", h.listStudents)
	students.GET("/:id", h.getStudent)
	students.POST("/import", h.importStudents, manager)
	students.POST("/:id/guardians", h.linkGuardian, manager)
	students.GET("/:id/guardians", h.listGuardians)
	students.POST("/:id/link-user", h.linkUser, manager)

	teachers := api.Group("/teachers", authMw)
	teachers.POST("", h.createTeacher, manager)
	teachers.GET("", h.listTeachers)

	dapodik := api.Group("/dapodik", authMw)
	dapodik.POST("/import/students", h.importDapodikStudents, manager)
	dapodik.POST("/import/teachers", h.importDapodikTeachers, manager)
	dapodik.GET("/export/students", h.exportDapodikStudents, manager)
	dapodik.GET("/export/teachers", h.exportDapodikTeachers, manager)
}

func (h *Handler) importDapodikStudents(c echo.Context) error {
	result, err := h.service.ImportDapodikStudentsCSV(c.Request().Context(), tenantID(c), c.Request().Body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, result)
}

func (h *Handler) importDapodikTeachers(c echo.Context) error {
	result, err := h.service.ImportDapodikTeachersCSV(c.Request().Context(), tenantID(c), c.Request().Body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, result)
}

func (h *Handler) exportDapodikStudents(c echo.Context) error {
	csvBody, err := h.service.ExportDapodikStudentsCSV(c.Request().Context(), tenantID(c))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	c.Response().Header().Set(echo.HeaderContentType, "text/csv; charset=utf-8")
	c.Response().Header().Set(echo.HeaderContentDisposition, `attachment; filename="dapodik-siswa.csv"`)
	return c.String(http.StatusOK, csvBody)
}

func (h *Handler) exportDapodikTeachers(c echo.Context) error {
	csvBody, err := h.service.ExportDapodikTeachersCSV(c.Request().Context(), tenantID(c))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	c.Response().Header().Set(echo.HeaderContentType, "text/csv; charset=utf-8")
	c.Response().Header().Set(echo.HeaderContentDisposition, `attachment; filename="dapodik-guru.csv"`)
	return c.String(http.StatusOK, csvBody)
}

type linkUserRequest struct {
	UserID string `json:"user_id"`
}

func (h *Handler) linkUser(c echo.Context) error {
	var req linkUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.LinkUser(c.Request().Context(), tenantID(c), c.Param("id"), req.UserID); err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "linked"})
}

type studentRequest struct {
	NIS       string `json:"nis"`
	NISN      string `json:"nisn"`
	FullName  string `json:"full_name"`
	Gender    string `json:"gender"`
	BirthDate string `json:"birth_date"`
}

func (h *Handler) createStudent(c echo.Context) error {
	var req studentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	student, err := h.service.CreateStudent(c.Request().Context(), tenantID(c), CreateStudentInput{
		NIS:       req.NIS,
		NISN:      req.NISN,
		FullName:  req.FullName,
		Gender:    req.Gender,
		BirthDate: req.BirthDate,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"student": student})
}

func (h *Handler) listStudents(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	result, err := h.service.ListStudents(c.Request().Context(), tenantID(c), limit, offset, c.QueryParam("search"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, result)
}

func (h *Handler) getStudent(c echo.Context) error {
	student, err := h.service.GetStudent(c.Request().Context(), tenantID(c), c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "student not found")
		}
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"student": student})
}

func (h *Handler) importStudents(c echo.Context) error {
	result, err := h.service.ImportStudentsCSV(c.Request().Context(), tenantID(c), c.Request().Body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, result)
}

type guardianRequest struct {
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"`
	Relation  string `json:"relation"`
	IsPrimary bool   `json:"is_primary"`
}

func (h *Handler) linkGuardian(c echo.Context) error {
	var req guardianRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	guardian, err := h.service.LinkGuardian(c.Request().Context(), tenantID(c), c.Param("id"), CreateGuardianInput{
		FullName:  req.FullName,
		Phone:     req.Phone,
		Relation:  req.Relation,
		IsPrimary: req.IsPrimary,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"guardian": guardian})
}

func (h *Handler) listGuardians(c echo.Context) error {
	guardians, err := h.service.ListStudentGuardians(c.Request().Context(), tenantID(c), c.Param("id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": guardians})
}

type teacherRequest struct {
	NIP      string `json:"nip"`
	NUPTK    string `json:"nuptk"`
	FullName string `json:"full_name"`
}

func (h *Handler) createTeacher(c echo.Context) error {
	var req teacherRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	teacher, err := h.service.CreateTeacher(c.Request().Context(), tenantID(c), req.NIP, req.NUPTK, req.FullName)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"teacher": teacher})
}

func (h *Handler) listTeachers(c echo.Context) error {
	teachers, err := h.service.ListTeachers(c.Request().Context(), tenantID(c))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": teachers})
}

func tenantID(c echo.Context) string {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return ""
	}
	return claims.TenantID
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
