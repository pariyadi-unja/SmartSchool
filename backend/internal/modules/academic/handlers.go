package academic

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/smartschool-id/smartschool/backend/internal/modules/identity"
	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

type Handler struct {
	service *Service
	issuer  *auth.TokenIssuer
	grades  *GradeService
}

func NewHandler(service *Service, issuer *auth.TokenIssuer, grades *GradeService) *Handler {
	return &Handler{service: service, issuer: issuer, grades: grades}
}

// RegisterRoutes mounts academic endpoints. Writes are operator/superadmin only.
func RegisterRoutes(api *echo.Group, h *Handler) {
	authMw := identity.AuthMiddleware(h.issuer)
	manager := identity.RequireRoles("superadmin", "operator")

	years := api.Group("/academic-years", authMw)
	years.POST("", h.createYear, manager)
	years.GET("", h.listYears)
	years.POST("/:id/activate", h.activateYear, manager)

	semesters := api.Group("/semesters", authMw)
	semesters.POST("", h.createSemester, manager)
	semesters.POST("/:id/activate", h.activateSemester, manager)
	semesters.GET("/active", h.activeSemester)

	subjects := api.Group("/subjects", authMw)
	subjects.POST("", h.createSubject, manager)
	subjects.GET("", h.listSubjects)

	groups := api.Group("/class-groups", authMw)
	groups.POST("", h.createClassGroup, manager)
	groups.GET("", h.listClassGroups)
	groups.POST("/:id/enroll", h.enroll, manager)

	assignments := api.Group("/teaching-assignments", authMw)
	assignments.POST("", h.createAssignment, manager)
	assignments.GET("", h.listAssignments)

	schedules := api.Group("/schedules", authMw)
	schedules.POST("", h.createSchedule, manager)
	schedules.GET("", h.listSchedules)

	calendar := api.Group("/calendar", authMw)
	calendar.POST("", h.addCalendarEvent, manager)
	calendar.GET("", h.listCalendarEvents)
	calendar.DELETE("/:id", h.deleteCalendarEvent, manager)

	substitutions := api.Group("/schedule-substitutions", authMw)
	substitutions.POST("", h.createSubstitution, manager)
	substitutions.GET("", h.listSubstitutions)

	grades := api.Group("/grades", authMw)
	grades.GET("/teaching-assignments/:id", h.listGrades)
	grades.POST("/teaching-assignments/:id", h.setGrades, manager)
	grades.DELETE("/:id", h.deleteGrade, manager)

	api.GET("/report-card", h.reportCard, authMw)
}

type yearRequest struct {
	Name     string `json:"name"`
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
}

func (h *Handler) createYear(c echo.Context) error {
	var req yearRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	year, err := h.service.CreateAcademicYear(c.Request().Context(), tenantID(c), req.Name, req.StartsOn, req.EndsOn)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"academic_year": year})
}

func (h *Handler) listYears(c echo.Context) error {
	years, err := h.service.ListAcademicYears(c.Request().Context(), tenantID(c))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": years})
}

func (h *Handler) activateYear(c echo.Context) error {
	if err := h.service.ActivateAcademicYear(c.Request().Context(), tenantID(c), c.Param("id")); err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "activated"})
}

type semesterRequest struct {
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	StartsOn       string `json:"starts_on"`
	EndsOn         string `json:"ends_on"`
}

func (h *Handler) createSemester(c echo.Context) error {
	var req semesterRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	semester, err := h.service.CreateSemester(c.Request().Context(), tenantID(c),
		req.AcademicYearID, req.Name, req.StartsOn, req.EndsOn)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"semester": semester})
}

func (h *Handler) activateSemester(c echo.Context) error {
	if err := h.service.ActivateSemester(c.Request().Context(), tenantID(c), c.Param("id")); err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "activated"})
}

func (h *Handler) activeSemester(c echo.Context) error {
	semester, err := h.service.ActiveSemester(c.Request().Context(), tenantID(c))
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"semester": semester})
}

type subjectRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (h *Handler) createSubject(c echo.Context) error {
	var req subjectRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	subject, err := h.service.CreateSubject(c.Request().Context(), tenantID(c),
		strings.TrimSpace(req.Code), strings.TrimSpace(req.Name))
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"subject": subject})
}

func (h *Handler) listSubjects(c echo.Context) error {
	subjects, err := h.service.ListSubjects(c.Request().Context(), tenantID(c))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": subjects})
}

type classGroupRequest struct {
	SemesterID        string `json:"semester_id"`
	Name              string `json:"name"`
	GradeLevel        int    `json:"grade_level"`
	HomeroomTeacherID string `json:"homeroom_teacher_id"`
}

func (h *Handler) createClassGroup(c echo.Context) error {
	var req classGroupRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	group, err := h.service.CreateClassGroup(c.Request().Context(), tenantID(c),
		req.SemesterID, strings.TrimSpace(req.Name), req.GradeLevel, req.HomeroomTeacherID)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"class_group": group})
}

func (h *Handler) listClassGroups(c echo.Context) error {
	groups, err := h.service.ListClassGroups(c.Request().Context(), tenantID(c))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": groups})
}

type enrollRequest struct {
	StudentID string `json:"student_id"`
}

func (h *Handler) enroll(c echo.Context) error {
	var req enrollRequest
	if err := c.Bind(&req); err != nil || req.StudentID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "student_id is required")
	}
	if err := h.service.EnrollStudent(c.Request().Context(), tenantID(c), c.Param("id"), req.StudentID); err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "enrolled"})
}

type assignmentRequest struct {
	SemesterID   string `json:"semester_id"`
	TeacherID    string `json:"teacher_id"`
	SubjectID    string `json:"subject_id"`
	ClassGroupID string `json:"class_group_id"`
}

func (h *Handler) createAssignment(c echo.Context) error {
	var req assignmentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	assignment, err := h.service.CreateTeachingAssignment(c.Request().Context(), tenantID(c),
		req.SemesterID, req.TeacherID, req.SubjectID, req.ClassGroupID)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"teaching_assignment": assignment})
}

func (h *Handler) listAssignments(c echo.Context) error {
	assignments, err := h.service.ListTeachingAssignments(c.Request().Context(), tenantID(c))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": assignments})
}

type scheduleRequest struct {
	TeachingAssignmentID string `json:"teaching_assignment_id"`
	Day                  int    `json:"day_of_week"`
	From                 string `json:"starts_at"`
	To                   string `json:"ends_at"`
	Room                 string `json:"room"`
}

func (h *Handler) createSchedule(c echo.Context) error {
	var req scheduleRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	schedule, err := h.service.CreateSchedule(c.Request().Context(), tenantID(c), CreateScheduleInput{
		TeachingAssignmentID: req.TeachingAssignmentID,
		Day:                  req.Day,
		From:                 req.From,
		To:                   req.To,
		Room:                 req.Room,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"schedule": schedule})
}

func (h *Handler) listSchedules(c echo.Context) error {
	schedules, err := h.service.ListSchedules(c.Request().Context(), tenantID(c), c.QueryParam("class_group_id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": schedules})
}

type calendarEventRequest struct {
	Date        string `json:"date"`
	Kind        string `json:"kind"`
	Description string `json:"description"`
}

func (h *Handler) addCalendarEvent(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	var req calendarEventRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	event, err := h.service.AddCalendarEvent(c.Request().Context(), claims.TenantID,
		req.Date, req.Kind, req.Description, claims.Subject)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"event": event})
}

func (h *Handler) listCalendarEvents(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	month := c.QueryParam("month")
	if month == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "month (YYYY-MM) is required")
	}
	events, err := h.service.ListCalendarEvents(c.Request().Context(), claims.TenantID, month)
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": events})
}

func (h *Handler) deleteCalendarEvent(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	if err := h.service.DeleteCalendarEvent(c.Request().Context(), claims.TenantID, c.Param("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "event not found")
		}
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "deleted"})
}

type substitutionRequest struct {
	ScheduleID          string `json:"schedule_id"`
	Date                string `json:"date"`
	SubstituteTeacherID string `json:"substitute_teacher_id"`
	Reason              string `json:"reason"`
}

func (h *Handler) createSubstitution(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	var req substitutionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	substitution, err := h.service.CreateSubstitution(c.Request().Context(), claims.TenantID, CreateSubstitutionInput{
		ScheduleID:          req.ScheduleID,
		SubstitutionDate:    req.Date,
		SubstituteTeacherID: req.SubstituteTeacherID,
		Reason:              req.Reason,
		RecordedByUserID:    claims.Subject,
	})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusCreated, map[string]any{"substitution": substitution})
}

func (h *Handler) listSubstitutions(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	date := c.QueryParam("date")
	if date == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "date (YYYY-MM-DD) is required")
	}
	substitutions, err := h.service.ListSubstitutions(c.Request().Context(), claims.TenantID, date)
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": substitutions})
}

type setGradesRequest struct {
	Title     string            `json:"title"`
	GradeType string            `json:"grade_type"`
	Scores    []GradeEntryInput `json:"scores"`
}

func (h *Handler) setGrades(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	var req setGradesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	set, err := h.grades.SetGrades(c.Request().Context(), claims.TenantID,
		c.Param("id"), claims.Subject, SetGradesInput{
			Title:     req.Title,
			GradeType: req.GradeType,
			Scores:    req.Scores,
		})
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]int{"records": set})
}

func (h *Handler) listGrades(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	list, err := h.grades.ListGrades(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		return internalError(err)
	}
	return c.JSON(http.StatusOK, list)
}

func (h *Handler) deleteGrade(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	if err := h.grades.DeleteGrade(c.Request().Context(), claims.TenantID, c.Param("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "grade not found")
		}
		return internalError(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) reportCard(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	studentID := c.QueryParam("student_id")
	semesterID := c.QueryParam("semester_id")
	if studentID == "" || semesterID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "student_id and semester_id are required")
	}

	report, err := h.grades.ReportCard(c.Request().Context(), claims.TenantID, semesterID, studentID)
	if err != nil {
		return badRequest(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"report": report})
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
