package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/redis/go-redis/v9"

	"github.com/smartschool-id/smartschool/backend/internal/modules/academic"
	"github.com/smartschool-id/smartschool/backend/internal/modules/attendance"
	"github.com/smartschool-id/smartschool/backend/internal/modules/audit"
	"github.com/smartschool-id/smartschool/backend/internal/modules/bk"
	"github.com/smartschool-id/smartschool/backend/internal/modules/cbt"
	"github.com/smartschool-id/smartschool/backend/internal/modules/extracurricular"
	"github.com/smartschool-id/smartschool/backend/internal/modules/finance"
	"github.com/smartschool-id/smartschool/backend/internal/modules/identity"
	"github.com/smartschool-id/smartschool/backend/internal/modules/lms"
	"github.com/smartschool-id/smartschool/backend/internal/modules/operations"
	"github.com/smartschool-id/smartschool/backend/internal/modules/people"
	"github.com/smartschool-id/smartschool/backend/internal/modules/ppdb"
	"github.com/smartschool-id/smartschool/backend/internal/modules/school"
	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
	"github.com/smartschool-id/smartschool/backend/internal/platform/config"
)

type Deps struct {
	Cfg             config.Config
	Logger          *slog.Logger
	DB              *pgxpool.Pool
	Redis           *redis.Client
	Identity        *identity.Service
	IdentityRoute   *identity.Handler
	AcademicRoute   *academic.Handler
	PeopleRoute     *people.Handler
	SchoolRoute     *school.Handler
	AttendanceRoute *attendance.Handler
	LmsRoute        *lms.Handler
	CbtRoute        *cbt.Handler
	PpdbAdminRoute  *ppdb.Handler
	PpdbPublicRoute *ppdb.Handler
	FinanceRoute    *finance.Handler
	BkRoute         *bk.Handler
	AuditRoute      *audit.Handler
	ExtracurricularRoute *extracurricular.Handler
	OperationsRoute *operations.Handler
	Issuer          *auth.TokenIssuer
	BuildSHA        string
}

func New(d Deps) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(requestLogger(d.Logger))

	e.GET("/health/live", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	e.GET("/health/ready", readinessHandler(d.DB, d.Redis))

	api := e.Group("/api/v1")
	api.GET("", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"name":        "Smart School API",
			"version":     "v1",
			"environment": d.Cfg.Environment,
			"revision":    d.BuildSHA,
		})
	})

	identity.RegisterRoutes(api, d.IdentityRoute)
	academic.RegisterRoutes(api, d.AcademicRoute)
	people.RegisterRoutes(api, d.PeopleRoute)
	school.RegisterRoutes(api, d.SchoolRoute)
	attendance.RegisterRoutes(api, d.AttendanceRoute)
	lms.RegisterRoutes(api, d.LmsRoute)
	cbt.RegisterRoutes(api, d.CbtRoute)
	ppdb.RegisterAdminRoutes(api, d.PpdbAdminRoute)
	finance.RegisterRoutes(api, d.FinanceRoute)
	bk.RegisterRoutes(api, d.BkRoute)
	extracurricular.RegisterRoutes(api, d.ExtracurricularRoute)
	operations.RegisterRoutes(api, d.OperationsRoute)
	api.GET("/audit", d.AuditRoute.List,
		identity.AuthMiddleware(d.Issuer), identity.RequireRoles("superadmin"))
	ppdb.RegisterPublicRoutes(e, d.PpdbPublicRoute, d.Cfg.DefaultTenantSlug)

	return e
}

func readinessHandler(db *pgxpool.Pool, redisClient *redis.Client) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "not_ready", "dependency": "postgres"})
		}
		if err := redisClient.Ping(ctx).Err(); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "not_ready", "dependency": "redis"})
		}

		return c.JSON(http.StatusOK, map[string]string{"status": "ready"})
	}
}

func requestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			started := time.Now()
			err := next(c)
			logger.Info("HTTP request",
				"method", c.Request().Method,
				"path", c.Path(),
				"status", c.Response().Status,
				"request_id", c.Response().Header().Get(echo.HeaderXRequestID),
				"latency_ms", time.Since(started).Milliseconds(),
			)
			return err
		}
	}
}
