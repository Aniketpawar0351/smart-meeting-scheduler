package http

import (
	"context"
	"expvar"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/domain"
	"github.com/Aniketpawar0351/smart-meeting-scheduler/middleware"

	"golang.org/x/crypto/acme/autocert"
)

type App struct {
	ln     net.Listener
	mux    *http.ServeMux
	server *http.Server
	l      *slog.Logger

	Addr   string
	Domain string

	// Internal Services
	UserService      domain.UserService
	SchedulerService domain.SchedulerService
}

func NewApp(Addr string, l *log.Logger, sl *slog.Logger) *App {
	sm := http.NewServeMux()
	ss := http.NewServeMux()

	ss.Handle("/api/v1/", http.StripPrefix("/api/v1", sm))
	sm.Handle("/debug/vars", expvar.Handler())

	a := &App{
		l: sl,
		server: &http.Server{
			ErrorLog: l,
		},
		mux: sm,
	}

	stack := middleware.CreateStack(middleware.CORS, middleware.RecoverPanic)
	handler := stack(ss)
	a.server.Handler = handler

	a.registerUserRoutes()
	a.registerSchedulerRoutes()

	return a
}

func (a *App) Open() (err error) {

	if a.Domain != "" {
		a.ln = autocert.NewListener(a.Domain)
	} else {
		a.l.Debug("Running server on ", "addr", a.Addr)
		if a.ln, err = net.Listen("tcp", a.Addr); err != nil {
			return err
		}
	}

	go func() {
		if err := a.server.Serve(a.ln); err != nil {
			a.l.Error("unable to run the server: ", "err", err)
		}
	}()

	return nil
}

// ShutdownTimeout is the time given for outstanding requests to finish before shutdown.
const ShutdownTimeout = 10 * time.Second

// Close gracefully shuts down the server.
func (a *App) Close() (err error) {
	log.Print("Shutting down the server")
	ctx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
	defer cancel()

	if err = a.server.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
	return err
}

func (a *App) UseTLS() bool {
	return a.Domain != ""
}

func (a *App) Scheme() string {
	if a.UseTLS() {
		return "https"
	}
	return "http"
}

func (a *App) Port() int {
	if a.ln == nil {
		return 0
	}
	return a.ln.Addr().(*net.TCPAddr).Port
}

func (a *App) URL() string {
	scheme, port := a.Scheme(), a.Port()

	domain := "localhost"
	if a.Domain != "" {
		domain = a.Domain
	}

	if (scheme == "http" && port == 80) || (scheme == "https" && port == 443) {
		return fmt.Sprintf("%s://%s", scheme, domain)
	}
	return fmt.Sprintf("%s://%s:%d", scheme, domain, port)
}

func ListenAndServeTLSRedirect(domain string) error {
	return http.ListenAndServe(
		":80",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://"+domain, http.StatusFound)
		}),
	)
}

func ListenAndServeDebug() error {
	h := http.NewServeMux()
	return http.ListenAndServe(":6060", h)
}
