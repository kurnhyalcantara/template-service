package bootstrap

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/koer/koer-module/pkg/connection"
	"github.com/koer/koer-module/pkg/logger"
	"github.com/koer/koer-module/pkg/server"
	"github.com/koer/koer-module/pkg/tracing"
	authv1 "github.com/kurnhyalcantara/koer-base-protobuf/gen/go/auth-service/v1"
	userv1 "github.com/kurnhyalcantara/koer-base-protobuf/gen/go/user-service/v1"
	"google.golang.org/grpc"

	svcconfig "github.com/koer/template-service/config"
	"github.com/koer/template-service/internal/delivery/grpc/handler"
	"github.com/koer/template-service/internal/delivery/grpc/interceptor"
	mysqlrepo "github.com/koer/template-service/internal/repository/mysql"
	"github.com/koer/template-service/internal/usecase"
	platformdb "github.com/koer/template-service/platform/db"
)

// App wires all dependencies and runs the service.
type App struct {
	Config svcconfig.Config
}

// NewApp creates a new application instance with the given configuration.
func NewApp(cfg svcconfig.Config) *App {
	return &App{Config: cfg}
}

// Run initialises infrastructure, wires dependencies, and starts the gRPC
// server. It blocks until an OS interrupt or SIGTERM is received.
func (a *App) Run() error {
	cfg := a.Config

	log := logger.New(cfg.Logger)
	log.Info().
		Msg("starting service")

	// ── Shutdown context ─────────────────────────────────────────────────────
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ── Tracing ──────────────────────────────────────────────────────────────
	tp, err := tracing.NewProvider(ctx, cfg.Tracing)
	if err != nil {
		return fmt.Errorf("init tracing: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			log.Error().Err(err).Msg("tracing shutdown error")
		}
	}()

	// ── PostgreSQL (platform adapter) ──────────────────────────────────────────────
	postgresql, err := platformdb.NewPostgreSQL(cfg.PostgreSQL)
	if err != nil {
		return fmt.Errorf("postgresql: %w", err)
	}
	defer postgresql.Close()

	if err := postgresql.Ping(ctx); err != nil {
		return fmt.Errorf("postgresql ping: %w", err)
	}
	log.Info().Msg("postgresql connected")

	// ── Redis (platform adapter) ──────────────────────────────────────────────
	redis := platformdb.NewRedis(cfg.Redis)
	defer redis.Close()

	if err := redis.Ping(ctx); err != nil {
		return fmt.Errorf("redis ping: %w", err)
	}
	log.Info().Msg("redis connected")

	// ── gRPC clients (centralised via koer-module) ───────────────────────────
	cfg.Init()
	grpcMgr, err := connection.NewGRPCClientManager(cfg.GRPCClient)
	if err != nil {
		return fmt.Errorf("init grpc client manager: %w", err)
	}
	defer grpcMgr.Close()

	authConn, err := grpcMgr.Conn("auth-service")
	if err != nil {
		return fmt.Errorf("get auth service conn: %w", err)
	}
	authClient := authv1.NewAuthServiceClient(authConn)

	userConn, err := grpcMgr.Conn("user-service")
	if err != nil {
		return fmt.Errorf("get user service conn: %w", err)
	}
	_ = userv1.NewUserServiceClient(userConn)

	// ── Wire: repository → usecase → handler ─────────────────────────────────
	userRepo := mysqlrepo.NewUserRepository(postgresql.DB)
	userUC := usecase.NewUserUseCase(userRepo)
	userHandler := handler.NewUserHandler(userUC, log)

	// ── gRPC server ───────────────────────────────────────────────────────────
	authInterceptor := interceptor.NewAuthInterceptor(authClient, cfg.PublicMethods)

	grpcSrv := server.NewGRPCServer(cfg.GRPC,
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(log),
			interceptor.Logging(log),
			authInterceptor.Unary(),
		),
		grpc.ChainStreamInterceptor(
			interceptor.StreamRecovery(log),
			interceptor.StreamLogging(log),
			authInterceptor.Stream(),
		),
	)

	userv1.RegisterUserServiceServer(grpcSrv.Server(), userHandler)

	go func() {
		log.Info().Int("port", cfg.GRPC.Port).Msg("gRPC server starting")
		if err := grpcSrv.Start(); err != nil {
			log.Fatal().Err(err).Msg("gRPC server error")
		}
	}()

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	<-ctx.Done()
	log.Info().Msg("shutdown signal received, draining...")
	grpcSrv.Stop()
	log.Info().Msg("shutdown complete")

	return nil
}
