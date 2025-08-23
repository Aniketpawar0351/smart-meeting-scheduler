package middleware

import (
	"net/http"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/pkg"
)

func RecoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				pkg.ReportPanic(err)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
