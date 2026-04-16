package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/taskservice/internal/config"
	infrastructurepostgres "example.com/taskservice/internal/infrastructure/postgres"
	postgresrepo "example.com/taskservice/internal/repository/postgres"
	transporthttp "example.com/taskservice/internal/transport/http"
	swaggerdocs "example.com/taskservice/internal/transport/http/docs"
	httphandlers "example.com/taskservice/internal/transport/http/handlers"
	patientusecase "example.com/taskservice/internal/usecase/patient"
	schedulersvc "example.com/taskservice/internal/usecase/scheduler"
	"example.com/taskservice/internal/usecase/task"
	templateusecase "example.com/taskservice/internal/usecase/template"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg := config.LoadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := infrastructurepostgres.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		logger.Error("open postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	taskRepo := postgresrepo.New(pool)
	taskUsecase := task.NewService(taskRepo)
	taskHandler := httphandlers.NewTaskHandler(taskUsecase)

	patientRepo := postgresrepo.NewPatientRepository(pool)
	patientUsecase := patientusecase.NewService(patientRepo)
	patientHandler := httphandlers.NewPatientHandler(patientUsecase)

	templateRepo := postgresrepo.NewTemplateRepository(pool)
	templateUsecase := templateusecase.NewService(templateRepo)

	scheduler := schedulersvc.NewService(templateRepo, taskRepo, patientRepo)
	templateHandler := httphandlers.NewTemplateHandler(templateUsecase, scheduler, patientUsecase)

	docsHandler := swaggerdocs.NewHandler()
	router := transporthttp.NewRouter(patientHandler, taskHandler, templateHandler, docsHandler)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown http server", "error", err)
		}
	}()

	logger.Info("http server started", "addr", cfg.HTTPAddr)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("listen and serve", "error", err)
		os.Exit(1)
	}
}
