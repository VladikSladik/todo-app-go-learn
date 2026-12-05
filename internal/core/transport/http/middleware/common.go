package core_http_middleware

import (
	"context"
	"net/http"
	"time"

	core_logger "github.com/VladikSladik/todo-app-go-learn/internal/core/logger"
	core_http_response "github.com/VladikSladik/todo-app-go-learn/internal/core/transport/http/response"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const requestIdHeader = "X-Request-ID"

func RequestId() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get(requestIdHeader)

			if requestId == "" {
				requestId = uuid.NewString()
			}

			r.Header.Set(requestIdHeader, requestId)
			w.Header().Set(requestIdHeader, requestId)

			next.ServeHTTP(w, r)
		})
	}
}

func Logger(log *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get(requestIdHeader)
			l := log.With(
				zap.String("requestId", requestId),
				zap.String("url", r.URL.String()),
			)

			ctx := context.WithValue(r.Context(), "log", l)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)
			responseHandler := core_http_response.NewResponseHTTPHandler(log, w)

			defer func() {
				if p := recover(); p != nil {
					responseHandler.PanicResolve(p, "http middle ware unexpected panic")
				}
			}()

			next.ServeHTTP(w, r)

		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)

			rw := core_http_response.NewHttpResponseWriter(w)

			before := time.Now()

			next.ServeHTTP(rw, r)

			log.Debug(
				"<==== done http request",
				zap.Int("status code", rw.GetStatusCodeOrPanic()),
				zap.Duration("latency ", time.Now().Sub(before)))

		})
	}
}
