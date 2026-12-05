package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	core_logger "github.com/VladikSladik/todo-app-go-learn/internal/core/logger"
	core_http_middleware "github.com/VladikSladik/todo-app-go-learn/internal/core/transport/http/middleware"
	core_http_server "github.com/VladikSladik/todo-app-go-learn/internal/core/transport/http/server"
	user_transport_http "github.com/VladikSladik/todo-app-go-learn/internal/features/users/transport"
	"go.uber.org/zap"
)

func main() {
	fmt.Println("123")

	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)

	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())

	if err != nil {
		panic(fmt.Errorf("logger init error: %w", err))
		os.Exit(1)
	}

	defer logger.Close()

	logger.Debug("start todo app")

	usersTransportHttp := user_transport_http.NewUsersHTTPHandlers(nil)
	userRoutes := usersTransportHttp.Routes()

	apiVersionRouter := core_http_server.NewApiVersionRouter(core_http_server.ApiVersion1)

	apiVersionRouter.RegisterRoutes(userRoutes...)

	middlewares := []core_http_middleware.Middleware{
		core_http_middleware.RequestId(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
	}

	httpServer := core_http_server.NewHttpServer(
		core_http_server.NewMustConfig(),
		logger,
		middlewares,
	)

	httpServer.RegisterApiRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP ERRORS", zap.Error(err))
	}

}
