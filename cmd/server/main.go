package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	jwtauth "github.com/ustithegod/event-booker/internal/auth/jwt"
	"github.com/ustithegod/event-booker/internal/config"
	"github.com/ustithegod/event-booker/internal/lib/sl"
	emailnotifier "github.com/ustithegod/event-booker/internal/notifier/email"
	bookingrepo "github.com/ustithegod/event-booker/internal/repository/booking"
	eventrepo "github.com/ustithegod/event-booker/internal/repository/event"
	userrepo "github.com/ustithegod/event-booker/internal/repository/user"
	bookingservice "github.com/ustithegod/event-booker/internal/service/booking"
	eventservice "github.com/ustithegod/event-booker/internal/service/event"
	userservice "github.com/ustithegod/event-booker/internal/service/user"
	transporthttp "github.com/ustithegod/event-booker/internal/transport/http"
	bookingexpirer "github.com/ustithegod/event-booker/internal/worker/booking_expirer"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/logger"
)

const (
	envLocal = "local"
	envProd  = "prod"
)

func main() {
	cfg := config.MustLoad()

	log := mustInitLogger(cfg.Logger)
	log.Info("logger initialized")

	db, err := dbpg.New(cfg.DB.Dsn, nil, &dbpg.Options{
		MaxOpenConns:    cfg.DB.MaxOpenConns,
		MaxIdleConns:    cfg.DB.MaxIdleConns,
		ConnMaxLifetime: cfg.DB.ConnMaxLifetime,
	})
	if err != nil {
		log.Error("failed to initialize db connection", sl.Err(err))
		panic("failed to initialize db connection: " + err.Error())
	}
	defer closeDB(log, db)

	userRepository := userrepo.NewRepository(db)
	eventRepository := eventrepo.NewRepository(db)
	bookingRepository := bookingrepo.NewRepository(db)

	userService := userservice.NewService(userRepository)
	eventService := eventservice.NewService(eventRepository)
	bookingService := bookingservice.NewService(db, bookingRepository, eventRepository, userRepository)
	jwtService := jwtauth.NewService(cfg.Auth.JWTSecret, cfg.Auth.JWTTTL)
	notifier := emailnotifier.NewService(cfg.Notifier.FromEmail, log)

	router := transporthttp.NewRouter(userService, eventService, bookingService, jwtService, log, cfg.Logger.Env)

	var bookingExpirerWorker *bookingexpirer.Worker
	if cfg.Scheduler.Enabled {
		bookingExpirerWorker, err = bookingexpirer.NewWorker(
			cfg.Scheduler.ExpireSpec,
			cfg.Scheduler.WithSeconds,
			cfg.Scheduler.BatchSize,
			bookingService,
			userService,
			eventService,
			notifier,
			log,
		)
		if err != nil {
			log.Error("failed to initialize booking expirer worker", sl.Err(err))
			panic("failed to initialize booking expirer worker: " + err.Error())
		}
	}

	server := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Info("http server starting", logger.String("address", cfg.HTTP.Address))

	errCh := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	if bookingExpirerWorker != nil {
		bookingExpirerWorker.Start()
		log.Info("booking expirer worker started")
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Error("http server stopped with error", sl.Err(err))
		panic("http server stopped: " + err.Error())
	case sig := <-sigCh:
		log.Info("shutdown signal received", logger.String("signal", sig.String()))
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("failed to shutdown http server", sl.Err(err))
	}

	if bookingExpirerWorker != nil {
		bookingExpirerWorker.Stop(shutdownCtx)
	}
}

func mustInitLogger(cfg config.LoggerConfig) logger.Logger {
	var log logger.Logger
	var err error

	switch cfg.Env {
	case envProd:
		log, err = logger.InitLogger(
			logger.SlogEngine,
			"event-booker",
			cfg.Env,
			logger.WithLevel(logger.WarnLevel),
			logger.WithRotation(cfg.Filename, cfg.MaxSize, cfg.MaxBackups, cfg.MaxAge),
		)
	case envLocal:
		log, err = logger.InitLogger(
			logger.SlogEngine,
			"event-booker",
			cfg.Env,
			logger.WithLevel(logger.InfoLevel),
			logger.WithRotation(cfg.Filename, 100, 5, 30),
		)
	default:
		err = errors.New("invalid env param name")
	}

	if err != nil {
		panic("failed to init logger: " + err.Error())
	}

	return log
}

func closeDB(log logger.Logger, db *dbpg.DB) {
	if db == nil {
		return
	}

	if err := db.Master.Close(); err != nil {
		log.Error("failed to close db", sl.Err(err))
	}
}
