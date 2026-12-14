package attendance

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/smartschool-id/smartschool/backend/internal/modules/audit"
	"github.com/smartschool-id/smartschool/backend/internal/modules/identity"
	"github.com/smartschool-id/smartschool/backend/internal/modules/notifications"
	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

type Handler struct {
	service       *Service
	issuer        *auth.TokenIssuer
	audit         *audit.Service
	notifications *notifications.Service
}

func NewHandler(service *Service, issuer *auth.TokenIssuer, auditSvc *audit.Service, notifSvc *notifications.Service) *Handler {
	return &Handler{service: service, issuer: issuer, audit: auditSvc, notifications: notifSvc}
}

// RegisterRoutes mounts attendance endpoints.
func RegisterRoutes(api *echo.Group, h *Handler) {
	authMw := identity.AuthMiddleware(h.issuer)
	manager := identity.RequireRoles("superadmin", "operator", "guru")

	sessions := api.Group("/attendance/sessions", authMw)
	sessions.POST("", h.createSession, manager)
	sessions.GET("/:id", h.sessionDetail)
	sessions.POST("/:id/records/bulk", h.bulkRecords, manager)

	records := api.Group("/attendance/records", authMw)
	records.PATCH("/:id", h.changeRecord, manager)

	summary := api.Group("/attendance/summary", authMw)
	summary.GET("", h.summary)
	summary.GET("/export", h.exportSummary)

	submissions := api.Group("/attendance/submissions", authMw)
	submissions.POST("", h.createSubmission)
	submissions.GET("/mine", h.mySubmissions)
	submissions.PATCH("/:id/photo", h.confirmPhoto)
	submissions.GET("/:id/photo-url", h.photoURL, manager)
	submissions.GET("", h.listSubmissions, manager)

	notif := api.Group("/notifications", authMw)
	notif.GET("", h.listNotifications)
	notif.PATCH("/:id/read", h.markNotificationRead)

	leaves := api.Group("/leave-requests", authMw)
	leaves.GET("", h.listLeaves)
	leaves.POST("", h.createLeave)
	leaves.PATCH("/:id/decide", h.decideLeave, manager)

	devices := api.Group("/attendance-devices", authMw, manager)
	devices.GET("", h.listDevices)
	devices.POST("", h.createDevice)
	devices.PATCH("/:id/status", h.setDeviceStatus)
	devices.POST("/:id/rotate-key", h.rotateDeviceKey)

	cards := api.Group("/rfid-cards", authMw, manager)
	cards.GET("", h.listCards)
	cards.POST("", h.addCard)
	cards.DELETE("/:id", h.removeCard)

	taps := api.Group("/rfid-taps", authMw, manager)
	taps.GET("", h.listTaps)
	taps.POST("/simulate", h.simulateTap)

	// Endpoint publik perangkat RFID: autentikasi lewat header X-Device-Key.
	api.POST("/iot/rfid/taps", h.deviceTap)
}

type createSessionRequest struct {
	ClassGroupID string `json:"class_group_id"`
	Date         string `json:"date"`
}

func (h *Handler) createSession(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	var req createSessionRequest
	if err := c.Bind(&req); err != nil || req.ClassGroupID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "class_group_id is required")
	}
	if req.Date == "" {
		req.Date = LocalDate(timeNow())
	}

	session, err := h.service.GetOrCreateSession(c.Request().Context(), claims.TenantID,
		req.ClassGroupID, req.Date, claims.Subject)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "class group not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	h.record(c, claims, "attendance_session_opened", "attendance_session", session.ID,
		audit.MapString("date", session.SessionDate))
	return c.JSON(http.StatusCreated, map[string]any{"session": session})
}

func (h *Handler) sessionDetail(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	detail, err := h.service.SessionDetail(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "session not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, detail)
}

type bulkRecordsRequest struct {
	Entries []BulkRecordInput `json:"entries"`
}

func (h *Handler) bulkRecords(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	var req bulkRecordsRequest
	if err := c.Bind(&req); err != nil || len(req.Entries) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "entries are required")
	}

	set, err := h.service.BulkSetRecords(c.Request().Context(), claims.TenantID,
		c.Param("id"), claims.Subject, req.Entries)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidStatus):
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrNotEnrolled):
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
		}
	}

	// Queue guardian notifications for every student marked absent (alpa).
	detail, detailErr := h.service.SessionDetail(c.Request().Context(), claims.TenantID, c.Param("id"))
	if detailErr == nil {
		date := detail.Session.SessionDate
		absentIDs := make([]string, 0)
		for _, entry := range req.Entries {
			if entry.Status == "absent" {
				absentIDs = append(absentIDs, entry.StudentID)
			}
		}
		if len(absentIDs) > 0 {
			if _, err := h.notifications.NotifyAbsences(c.Request().Context(), claims.TenantID, absentIDs, date); err != nil {
				c.Logger().Warn("queue absence notifications failed", "error", err)
			}
		}
		_ = date
	}

	h.record(c, claims, "attendance_records_set", "attendance_session", c.Param("id"),
		audit.MapString("count", itoa(set)))
	return c.JSON(http.StatusOK, map[string]int{"records": set})
}

type changeRecordRequest struct {
	Status string `json:"status"`
}

func (h *Handler) changeRecord(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	var req changeRecordRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.service.ChangeRecord(c.Request().Context(), claims.TenantID,
		c.Param("id"), req.Status, claims.Subject); err != nil {
		switch {
		case errors.Is(err, ErrInvalidStatus):
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrNotFound):
			return echo.NewHTTPError(http.StatusNotFound, "record not found")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
		}
	}

	h.record(c, claims, "attendance_record_changed", "attendance_record", c.Param("id"),
		audit.MapString("status", req.Status))
	return c.JSON(http.StatusOK, map[string]string{"status": req.Status})
}

func (h *Handler) summary(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	classGroupID := c.QueryParam("class_group_id")
	month := c.QueryParam("month")
	if classGroupID == "" || month == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "class_group_id and month (YYYY-MM) are required")
	}

	summary, err := h.service.MonthlySummary(c.Request().Context(), claims.TenantID, classGroupID, month)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}

	effectiveDays, err := h.service.calendar.EffectiveDaysInMonth(c.Request().Context(), claims.TenantID, month)
	if err != nil {
		effectiveDays = 0
	}
	return c.JSON(http.StatusOK, map[string]any{"items": summary, "effective_days": effectiveDays})
}

func (h *Handler) exportSummary(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	classGroupID := c.QueryParam("class_group_id")
	month := c.QueryParam("month")
	if classGroupID == "" || month == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "class_group_id and month (YYYY-MM) are required")
	}

	summary, err := h.service.MonthlySummary(c.Request().Context(), claims.TenantID, classGroupID, month)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	effectiveDays, _ := h.service.calendar.EffectiveDaysInMonth(c.Request().Context(), claims.TenantID, month)

	var builder strings.Builder
	builder.WriteString("NIS;Nama;Hadir;Izin;Sakit;Alpa;Hari Efektif;Persentase Kehadiran\n")
	for _, row := range summary {
		denominator := row.Present + row.Permission + row.Sick + row.Absent
		percent := "0%"
		if denominator > 0 {
			percent = fmt.Sprintf("%.1f%%", float64(row.Present)/float64(denominator)*100)
		}
		builder.WriteString(fmt.Sprintf("%s;%s;%d;%d;%d;%d;%d;%s\n",
			row.NIS, row.FullName, row.Present, row.Permission, row.Sick, row.Absent, effectiveDays, percent))
	}

	c.Response().Header().Set(echo.HeaderContentType, "text/csv; charset=utf-8")
	c.Response().Header().Set(echo.HeaderContentDisposition,
		fmt.Sprintf("attachment; filename=\"rekap-presensi-%s.csv\"", month))
	return c.String(http.StatusOK, builder.String())
}

type submissionRequest struct {
	ClientSubmissionID string     `json:"client_submission_id"`
	StudentID          string     `json:"student_id"`
	Latitude           float64    `json:"latitude"`
	Longitude          float64    `json:"longitude"`
	AccuracyM          float64    `json:"accuracy_m"`
	MockLocation       bool       `json:"mock_location"`
	ClientCreatedAt    *time.Time `json:"client_created_at"`
}

func (h *Handler) createSubmission(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	var req submissionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	submission, err := h.service.CreateSubmission(c.Request().Context(), claims.TenantID, CreateSubmissionInput{
		ClientSubmissionID: req.ClientSubmissionID,
		UserID:             claims.Subject,
		StudentID:          req.StudentID,
		Latitude:           req.Latitude,
		Longitude:          req.Longitude,
		AccuracyM:          req.AccuracyM,
		MockLocation:       req.MockLocation,
		ClientCreatedAt:    req.ClientCreatedAt,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if !submission.Duplicate {
		h.record(c, claims, "attendance_submitted", "attendance_submission", submission.ID,
			audit.MapString("result", submission.Result, "method", submission.Method))
	}
	status := http.StatusCreated
	if submission.Duplicate {
		status = http.StatusOK
	}
	return c.JSON(status, map[string]any{"submission": submission})
}

func (h *Handler) confirmPhoto(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	submission, err := h.service.ConfirmPhoto(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "submission not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"submission": submission})
}

func (h *Handler) mySubmissions(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	limit := parseInt(c.QueryParam("limit"), 30)
	items, err := h.service.MySubmissions(c.Request().Context(), claims.TenantID, claims.Subject, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) photoURL(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	url, err := h.service.PhotoURL(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "submission not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"url": url})
}

func (h *Handler) listSubmissions(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	limit := parseInt(c.QueryParam("limit"), 100)
	offset := parseInt(c.QueryParam("offset"), 0)
	result, err := h.service.ListSubmissions(c.Request().Context(), claims.TenantID,
		c.QueryParam("date"), c.QueryParam("result"), limit, offset)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, result)
}

type leaveRequest struct {
	StudentID     string `json:"student_id"`
	Kind          string `json:"kind"`
	StartsOn      string `json:"starts_on"`
	EndsOn        string `json:"ends_on"`
	Reason        string `json:"reason"`
	AttachmentKey string `json:"attachment_key"`
}

func (h *Handler) createLeave(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	var req leaveRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	studentID := req.StudentID
	if studentID == "" {
		resolved, err := h.service.StudentIDForUser(c.Request().Context(), claims.TenantID, claims.Subject)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		studentID = resolved
	}

	leave, err := h.service.CreateLeave(c.Request().Context(), claims.TenantID, studentID,
		req.Kind, req.StartsOn, req.EndsOn, req.Reason, req.AttachmentKey, claims.Subject)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	h.record(c, claims, "leave_requested", "leave_request", leave.ID,
		audit.MapString("kind", req.Kind, "starts_on", req.StartsOn, "ends_on", req.EndsOn))
	return c.JSON(http.StatusCreated, map[string]any{"leave": leave})
}

func (h *Handler) listLeaves(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListLeaves(c.Request().Context(), claims.TenantID,
		c.QueryParam("student_id"), c.QueryParam("status"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type decideLeaveRequest struct {
	Status string `json:"status"`
}

func (h *Handler) decideLeave(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req decideLeaveRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	applied, err := h.service.DecideLeave(c.Request().Context(), claims.TenantID,
		c.Param("id"), req.Status, claims.Subject)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	h.record(c, claims, "leave_decided", "leave_request", c.Param("id"),
		audit.MapString("status", req.Status, "records_applied", itoa(applied)))
	return c.JSON(http.StatusOK, map[string]any{"status": req.Status, "records_applied": applied})
}

// ---------- Perangkat RFID ----------

type deviceRequest struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

func (h *Handler) createDevice(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req deviceRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	device, key, err := h.service.CreateDevice(c.Request().Context(), claims.TenantID, req.Name, req.Location)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	// device_key hanya ditampilkan sekali di respons pembuatan.
	return c.JSON(http.StatusCreated, map[string]any{"device": device, "device_key": key})
}

func (h *Handler) listDevices(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListDevices(c.Request().Context(), claims.TenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type deviceStatusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) setDeviceStatus(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req deviceStatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.SetDeviceStatus(c.Request().Context(), claims.TenantID, c.Param("id"), req.Status); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "device not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"status": req.Status})
}

func (h *Handler) rotateDeviceKey(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	key, err := h.service.RotateDeviceKey(c.Request().Context(), claims.TenantID, c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "device not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"device_key": key})
}

type cardRequest struct {
	CardUID   string `json:"card_uid"`
	StudentID string `json:"student_id"`
	TeacherID string `json:"teacher_id"`
}

func (h *Handler) addCard(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req cardRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	card, err := h.service.AddCard(c.Request().Context(), claims.TenantID, req.CardUID, req.StudentID, req.TeacherID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"card": card})
}

func (h *Handler) listCards(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListCards(c.Request().Context(), claims.TenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) removeCard(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	if err := h.service.RemoveCard(c.Request().Context(), claims.TenantID, c.Param("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "card not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "removed"})
}

func (h *Handler) listTaps(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListTaps(c.Request().Context(), claims.TenantID, c.QueryParam("date"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type simulateTapRequest struct {
	CardUID string `json:"card_uid"`
}

func (h *Handler) simulateTap(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req simulateTapRequest
	if err := c.Bind(&req); err != nil || req.CardUID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "card_uid is required")
	}
	result, err := h.service.SimulateTap(c.Request().Context(), claims.TenantID, req.CardUID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	h.record(c, claims, "rfid_tap_simulated", "rfid_tap", req.CardUID,
		audit.MapString("result", result.Result))
	return c.JSON(http.StatusOK, map[string]any{"tap": result})
}

type deviceTapRequest struct {
	CardUID string `json:"card_uid"`
}

func (h *Handler) deviceTap(c echo.Context) error {
	deviceKey := c.Request().Header.Get("X-Device-Key")
	var req deviceTapRequest
	if err := c.Bind(&req); err != nil || req.CardUID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "card_uid is required")
	}
	result, err := h.service.DeviceTap(c.Request().Context(), deviceKey, req.CardUID)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"tap": result})
}

func (h *Handler) record(c echo.Context, claims *auth.AccessClaims, action, entityType, entityID string, changes map[string]any) {
	subject := claims.Subject
	ip := c.RealIP()
	h.audit.Record(c.Request().Context(), audit.Entry{
		TenantID:    claims.TenantID,
		ActorUserID: &subject,
		Action:      action,
		EntityType:  entityType,
		EntityID:    &entityID,
		RequestID:   requestIDFrom(c),
		IPAddress:   &ip,
		Changes:     changes,
	})
}

func (h *Handler) listNotifications(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	items, err := h.notifications.ListForUser(c.Request().Context(), claims.TenantID, claims.Subject, 50)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) markNotificationRead(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}

	if err := h.notifications.MarkRead(c.Request().Context(), claims.TenantID, claims.Subject, c.Param("id")); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "read"})
}

func requestIDFrom(c echo.Context) string {
	if id, ok := c.Get(echo.HeaderXRequestID).(string); ok {
		return id
	}
	return ""
}

func timeNow() time.Time {
	return time.Now()
}

func itoa(value int) string {
	return strconv.Itoa(value)
}

func parseInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return fallback
	}
	return value
}
