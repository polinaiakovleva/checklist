package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/polinaiakovleva/checklist/internal/core/logger"
	core_postgres_pool "github.com/polinaiakovleva/checklist/internal/core/repository/postgres/pool"
	core_http_middleware "github.com/polinaiakovleva/checklist/internal/core/transport/http/middleware"
	core_http_server "github.com/polinaiakovleva/checklist/internal/core/transport/http/server"
	users_postgres_repository "github.com/polinaiakovleva/checklist/internal/features/users/repository/postgres"
	users_service "github.com/polinaiakovleva/checklist/internal/features/users/service"
	users_transport_http "github.com/polinaiakovleva/checklist/internal/features/users/transport/http"
	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	fmt.Println("Hello, checklist")
	logger, err := logger.NewLogger(logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("initializing postgres connection pool")
	pool, err := core_postgres_pool.NewConnectionPool(ctx, core_postgres_pool.NewConfigMust())
	if err != nil {
		logger.Fatal("failed to ini postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initializaing feature", zap.String("feature", "users"))

	usersRepository := users_postgres_repository.NewUsersRepository(*pool)
	usersService := users_service.NewUsersService(usersRepository)
	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(usersService)

	logger.Debug("initializing HTTP server")

	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.RequestId(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
	)

	apiVerionRouter := core_http_server.NewAPIVerison(core_http_server.ApiVersion1)
	apiVerionRouter.RegisterRoutes(usersTransportHTTP.Routes()...)

	httpServer.RegisterAPIRouters(apiVerionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
