package core_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	core_logger "github.com/VladikSladik/todo-app-go-learn/internal/core/logger"
	core_http_middleware "github.com/VladikSladik/todo-app-go-learn/internal/core/transport/http/middleware"
	"go.uber.org/zap"
)

type HTTPServer struct {
	mux         *http.ServeMux
	config      Config
	log         *core_logger.Logger
	middlewares []core_http_middleware.Middleware
}

func NewHttpServer(config Config, log *core_logger.Logger, middlewares []core_http_middleware.Middleware) *HTTPServer {
	return &HTTPServer{
		mux:         http.NewServeMux(),
		config:      config,
		log:         log,
		middlewares: middlewares,
	}
}

func (h *HTTPServer) RegisterApiRouters(routers ...*ApiVersionRouter) {
	for _, router := range routers {
		prefix := "/api" + "/v" + string(router.apiVersion)

		h.mux.Handle(
			prefix+"/",
			http.StripPrefix(prefix, router),
		)

	}

}

func (h *HTTPServer) Run(ctx context.Context) error {

	mux := core_http_middleware.ChainMiddleWare(h.mux, h.middlewares...)
	server := http.Server{
		Addr:    h.config.Addr,
		Handler: mux,
	}

	h.log.Warn("start http server", zap.String("Addr", h.config.Addr))

	ch := make(chan error, 1)

	go func() {
		defer close(ch)
		err := server.ListenAndServe()

		if errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and serve http: %w", err)
		}
	case <-ctx.Done():
		h.log.Warn("shutDown http server")

		shutdownContext, cansel := context.WithTimeout(context.Background(), h.config.ShutDownTimeout)
		defer cansel()

		if err := server.Shutdown(shutdownContext); err != nil {
			_ = server.Close()

			return fmt.Errorf("shutdown http server:%w", err)

		}

		h.log.Warn("http server stopped")

	}

	return nil
}
