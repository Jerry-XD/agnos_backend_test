// Package app is the composition root. It builds dependencies explicitly
// (config → db → services → routes) and owns the server lifecycle, including
// graceful shutdown. This is where wiring lives — nothing else uses globals.
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"agnos_backend_test/internal/core/config"
	"agnos_backend_test/internal/core/database"
	"agnos_backend_test/internal/handlers/middlewares"
	"agnos_backend_test/internal/pkg/healthcheck"
	"agnos_backend_test/internal/pkg/hospital"
	"agnos_backend_test/internal/pkg/patient"
	"agnos_backend_test/internal/pkg/staff"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type App struct {
	cfg    *config.Config
	db     *gorm.DB
	engine *gin.Engine
}

func New(cfg *config.Config) (*App, error) {
	db, err := database.Connect(cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	if cfg.JWT.Secret == "" {
		cfg.JWT.Secret = randomSecret()
		logrus.Warn("jwt.secret not set — generated an ephemeral secret (tokens won't survive restarts). Set AGNOS_JWT_SECRET in production.")
	}

	a := &App{cfg: cfg, db: db}
	a.engine = a.buildRouter()
	return a, nil
}

func (a *App) DB() *gorm.DB { return a.db }

func (a *App) buildRouter() *gin.Engine {
	if a.cfg.App.Env != "local" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(
		gin.Recovery(),
		requestid.New(),
		cors.Default(),
		middlewares.Logger(),
		middlewares.Language(),
	)

	api := r.Group("/api")
	healthcheck.RegisterRoutes(api, healthcheck.NewEndpoint(healthcheck.NewService(a.db)))

	v1 := api.Group("/v1")
	auth := middlewares.Auth(a.cfg.JWT.Secret)

	hospitalRepo := hospital.NewRepository(a.db)

	staffRepo := staff.NewRepository(a.db)
	staffSvc := staff.NewService(staffRepo, hospitalRepo, a.cfg.JWT.Secret, time.Duration(a.cfg.JWT.ExpireHours)*time.Hour)
	staff.RegisterRoutes(v1, staff.NewEndpoint(staffSvc))

	// The real HIS isn't wired yet — use the mock client (3 canned records).
	// Swap to patient.NewHTTPHISClient(a.cfg.HIS.HospitalABaseURL, timeout) when live.
	hisClient := patient.NewMockHISClient()
	patientRepo := patient.NewRepository(a.db)
	patientEp := patient.NewEndpoint(patient.NewService(patientRepo, hisClient))
	patient.RegisterHISRoutes(v1, patientEp)    // GET /his/patients/:id  — public
	patient.RegisterRoutes(v1, patientEp, auth) // GET /patient/search    — requires login

	return r
}

// Run blocks until a shutdown signal, then drains in-flight requests gracefully.
func (a *App) Run() error {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", a.cfg.App.Port),
		Handler: a.engine,
	}

	go func() {
		logrus.Infof("server listening on %s (env=%s)", srv.Addr, a.cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logrus.Fatalf("server error: %s", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logrus.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return err
	}
	if sqlDB, err := a.db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	logrus.Info("shutdown complete")
	return nil
}

func randomSecret() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
