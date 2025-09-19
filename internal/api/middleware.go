package api

import (
	"net/http"
	"time"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" { id = uuid.New().String() }
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(NewCtxWithReqID(r.Context(), id)))
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.status = code
	lrw.ResponseWriter.WriteHeader(code)
}

func Logging(logger zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			lrw := &loggingResponseWriter{ResponseWriter: w, status: 200}
			next.ServeHTTP(lrw, r)
			logger.Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", lrw.status).
				Dur("dur", time.Since(start)).
				Str("req_id", GetReqID(r.Context())).
				Msg("http")
		})
	}
}
