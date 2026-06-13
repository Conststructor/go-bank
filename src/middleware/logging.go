package middleware

import (
	"net/http"
	"time"

	"go-bank/src/logger"
)

func Logging(next http.Handler) http.Handler {

	return http.HandlerFunc(func(write http.ResponseWriter, req *http.Request) {

		start := time.Now()

		next.ServeHTTP(write, req)

		logger.Log.Infof("%s %s %s", req.Method, req.URL.Path, time.Since(start))
	})
}
