package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/keszi000/external-readiness-checker/internal/config"
	"github.com/keszi000/external-readiness-checker/internal/healthcheck"
	"github.com/keszi000/external-readiness-checker/internal/logging"
)

type Server struct {
	cfg     config.ServerConfig
	logging config.LoggingConfig
	checks  []healthcheck.HealthCheck
	logger  *logging.Logger
}

type ReadinessResponse struct {
	Ready  bool                     `json:"ready"`
	Reason string                   `json:"reason"`
	Checks []healthcheck.CheckState `json:"checks"`
}

func New(cfg config.ServerConfig, loggingCfg config.LoggingConfig, checks []healthcheck.HealthCheck, logger *logging.Logger) *Server {
	if cfg.Listen == "" {
		cfg.Listen = config.DefaultListen
	}
	if cfg.Mode == "" {
		cfg.Mode = config.DefaultGinMode
	}

	return &Server{
		cfg:     cfg,
		logging: loggingCfg,
		checks:  checks,
		logger:  logger,
	}
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(s.cfg.Mode)
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/livez", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"alive": true})
	})

	router.GET("/readyz", func(c *gin.Context) {
		response := s.readiness()
		status := http.StatusOK
		if !response.Ready {
			status = http.StatusServiceUnavailable
		}

		if s.logging.LogReadinessRequests {
			s.logger.Info("readiness_request", logging.Fields{
				"ready":  response.Ready,
				"reason": response.Reason,
				"status": status,
			})
		}

		c.JSON(status, response)
	})

	return router
}

func (s *Server) Run(ctx context.Context) error {
	httpServer := &http.Server{
		Addr:    s.cfg.Listen,
		Handler: s.Router(),
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return nil
	case err := <-errCh:
		return err
	}
}

func (s *Server) readiness() ReadinessResponse {
	states := make([]healthcheck.CheckState, 0, len(s.checks))
	ready := true
	reason := "all required targets are healthy"

	for _, check := range s.checks {
		state := check.State()
		states = append(states, state)
		if state.Required && !state.Healthy && ready {
			ready = false
			reason = "required target " + state.Name + " is unhealthy: " + state.Reason
		}
	}

	return ReadinessResponse{
		Ready:  ready,
		Reason: reason,
		Checks: states,
	}
}
