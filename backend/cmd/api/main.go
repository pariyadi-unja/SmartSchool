package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	"github.com/smartschool-id/smartschool/backend/internal/modules/notifications"
	"github.com/smartschool-id/smartschool/backend/internal/modules/people"
	"github.com/smartschool-id/smartschool/backend/internal/modules/ppdb"
	"github.com/smartschool-id/smartschool/backend/internal/modules/school"
	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
	"github.com/smartschool-id/smartschool/backend/internal/platform/config"
	"github.com/smartschool-id/smartschool/backend/internal/platform/database"
	"github.com/smartschool-id/smartschool/backend/internal/platform/httpserver"
	"github.com/smartschool-id/smartschool/backend/internal/platform/objectstorage"
	"github.com/smartschool-id/smartschool/backend/internal/platform/redisstore"
)

// BuildSHA di-set saat build image (-ldflags -X main.BuildSHA=<git sha>).
var BuildSHA = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("load configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := database.Migrate(cfg.DatabaseURL); err != nil {
		logger.Error("run database migrations", "error", err)
		os.Exit(1)
	}
	logger.Info("database migrations applied")

	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connect to PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	redisClient, err := redisstore.Open(ctx, cfg.RedisURL)
	if err != nil {
		logger.Error("connect to Redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	if err := identity.EnsureSeed(ctx, db, cfg, logger); err != nil {
		logger.Error("seed identity data", "error", err)
		os.Exit(1)
	}

	issuer := auth.NewTokenIssuer(cfg.JWTSecret)
	auditService := audit.NewService(db, logger)
	identityService := identity.NewService(db, redisClient, issuer)
	identityHandler := identity.NewHandler(identityService, auditService, issuer, cfg.DefaultTenantSlug)

	storage, err := objectstorage.OpenStorageWithPublic(ctx, cfg.S3Endpoint, cfg.S3AccessKey,
		cfg.S3SecretKey, cfg.S3Bucket, cfg.S3UseSSL, cfg.S3PublicEndpoint, cfg.S3PublicSSL)
	if err != nil {
		logger.Error("connect to object storage", "error", err)
		os.Exit(1)
	}
	if err := storage.EnsureBucket(ctx); err != nil {
		logger.Error("ensure storage bucket", "error", err)
		os.Exit(1)
	}

	schoolService := school.NewService(db)
	schoolHandler := school.NewHandler(schoolService, issuer)
	academicService := academic.NewService(db, schoolService)
	attendanceService := attendance.NewService(db, storage, schoolService, academicService)
	gradeService := academic.NewGradeService(db, attendanceService)
	academicHandler := academic.NewHandler(academicService, issuer, gradeService)
	peopleHandler := people.NewHandler(people.NewService(db), issuer)

	notificationService := notifications.NewService(db)
	attendanceHandler := attendance.NewHandler(attendanceService, issuer, auditService, notificationService)

	// Retensi foto presensi (kepatuhan UU PDP): jalankan saat start + tiap 24 jam.
	go func() {
		runPhotoCleanup := func() {
			deleted, err := attendanceService.CleanupOldPhotos(ctx, cfg.PhotoRetentionMonths)
			if err != nil {
				logger.Warn("photo retention cleanup failed", "error", err)
				return
			}
			if deleted > 0 {
				logger.Info("photo retention cleanup", "deleted", deleted, "retention_months", cfg.PhotoRetentionMonths)
			}
		}
		runPhotoCleanup()
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runPhotoCleanup()
			}
		}
	}()

	lmsHandler := lms.NewHandler(lms.NewService(db, storage), issuer)
	cbtHandler := cbt.NewHandler(cbt.NewService(db), issuer)
	ppdbService := ppdb.NewService(db)
	ppdbAdminHandler := ppdb.NewHandler(ppdbService, issuer, redisClient)
	ppdbPublicHandler := ppdb.NewHandler(ppdbService, issuer, redisClient)
	financeHandler := finance.NewHandler(finance.NewService(db), issuer)
	extracurricularHandler := extracurricular.NewHandler(extracurricular.NewService(db), issuer)
	operationsHandler := operations.NewHandler(operations.NewService(db), issuer)
	bkHandler := bk.NewHandler(bk.NewService(db), issuer)

	server := httpserver.New(httpserver.Deps{
		Cfg:             cfg,
		Logger:          logger,
		DB:              db,
		Redis:           redisClient,
		Identity:        identityService,
		IdentityRoute:   identityHandler,
		AcademicRoute:   academicHandler,
		PeopleRoute:     peopleHandler,
		SchoolRoute:     schoolHandler,
		AttendanceRoute: attendanceHandler,
		LmsRoute:        lmsHandler,
		CbtRoute:        cbtHandler,
		PpdbAdminRoute:  ppdbAdminHandler,
		PpdbPublicRoute: ppdbPublicHandler,
		FinanceRoute:    financeHandler,
		BkRoute:         bkHandler,
		AuditRoute:      audit.NewHandler(auditService),
		ExtracurricularRoute: extracurricularHandler,
		OperationsRoute: operationsHandler,
		Issuer:          issuer,
		BuildSHA:        BuildSHA,
	})

	errCh := make(chan error, 1)
	go func() {
		logger.Info("API listening", "address", cfg.HTTPAddress(), "environment", cfg.Environment)
		errCh <- server.Start(cfg.HTTPAddress())
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("API stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown", "error", err)
			os.Exit(1)
		}
		logger.Info("API stopped")
	}
}
