package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/lubasinkal/v-star/pkg/server/middleware"
)

// DefaultCacheSize is the maximum number of cached responses per endpoint.
const DefaultCacheSize = 1000

// Option configures a Server. New applies options in order.
type Option func(*Server)

type customRoute struct {
	pattern string
	handler http.Handler
}

// WithRoute registers an additional route on every handler built by New.
// Patterns follow net/http.ServeMux syntax. A pattern that collides with a
// built-in route panics on registration, as ServeMux does.
func WithRoute(pattern string, handler http.Handler) Option {
	return func(s *Server) {
		if pattern == "" || handler == nil {
			return
		}
		s.customRoutes = append(s.customRoutes, customRoute{pattern: pattern, handler: handler})
	}
}

// WithMiddleware appends middleware inside the built-in logging and CORS
// stack. The first argument is outermost among the added components.
func WithMiddleware(mw ...middleware.Middleware) Option {
	return func(s *Server) {
		for _, m := range mw {
			if m != nil {
				s.extraMiddleware = append(s.extraMiddleware, m)
			}
		}
	}
}

// WithLogger sets the logger used by request-logging middleware. A nil logger
// selects log.Default().
func WithLogger(logger *log.Logger) Option {
	return func(s *Server) {
		s.logger = logger
	}
}

// WithCacheSize sets the maximum number of cached responses per endpoint.
// Non-positive values select DefaultCacheSize.
func WithCacheSize(size int) Option {
	return func(s *Server) {
		if size > 0 {
			s.cacheSize = size
		}
	}
}

// WithTimeouts overrides the HTTP read, write and idle timeouts.
func WithTimeouts(read, write, idle time.Duration) Option {
	return func(s *Server) {
		s.readTimeout = read
		s.writeTimeout = write
		s.idleTimeout = idle
	}
}

// Server holds the HTTP server configuration and routes. Embedded callers
// normally use Handler and own their own http.Server.
type Server struct {
	addr            string
	server          *http.Server
	cacheSize       int
	readTimeout     time.Duration
	writeTimeout    time.Duration
	idleTimeout     time.Duration
	customRoutes    []customRoute
	extraMiddleware []middleware.Middleware
	logger          *log.Logger
}

// New creates a Server configured to listen on addr.
func New(addr string, opts ...Option) *Server {
	s := &Server{
		addr:         addr,
		cacheSize:    DefaultCacheSize,
		readTimeout:  30 * time.Second,
		writeTimeout: 30 * time.Second,
		idleTimeout:  60 * time.Second,
		logger:       log.Default(),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Handler returns the composed HTTP handler with all routes, middleware,
// concurrency limiters and caches configured. It is safe to embed in any
// http.Server; each call builds a fresh handler with fresh caches.
func (s *Server) Handler() http.Handler {
	return s.routes()
}

// routes registers all routes and returns the composed handler.
func (s *Server) routes() http.Handler {
	cpu := runtime.NumCPU()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.healthHandler)
	s.handle(mux, "POST /value", s.pvHandler, 4*cpu, false)
	s.handle(mux, "POST /simulate", s.simulateHandler, cpu, false)
	s.handle(mux, "POST /annuity", s.annuityHandler, 4*cpu, true)
	s.handle(mux, "POST /reserve", s.reserveHandler, 4*cpu, true)
	s.handle(mux, "POST /profit", s.profitHandler, 4*cpu, true)
	s.handle(mux, "POST /valuation", s.valuationHandler, 4*cpu, true)
	for _, route := range s.customRoutes {
		mux.Handle(route.pattern, route.handler)
	}

	stack := append([]middleware.Middleware{
		middleware.LoggingWith(s.logger),
		middleware.CORS,
	}, s.extraMiddleware...)
	return middleware.CreateStack(stack...)(mux)
}

// handle registers a route with a per-route concurrency limiter and optional
// cache. Caching wraps the limiter so cache hits skip the slot wait.
func (s *Server) handle(mux *http.ServeMux, pattern string, handler http.HandlerFunc, concurrency int, cached bool) {
	h := http.Handler(handler)
	h = middleware.NewConcurrencyLimiterV(max(concurrency, 1)).Wrap(h)
	if cached {
		h = middleware.NewCache(s.cacheSize).Wrap(h)
	}
	mux.Handle(pattern, h)
}

// httpServer builds a new *http.Server from the current configuration.
func (s *Server) httpServer() *http.Server {
	return &http.Server{
		Addr:         s.addr,
		Handler:      s.Handler(),
		ReadTimeout:  s.readTimeout,
		WriteTimeout: s.writeTimeout,
		IdleTimeout:  s.idleTimeout,
	}
}

// Start registers routes and listens until the server is closed.
func (s *Server) Start() error {
	s.server = s.httpServer()
	return s.server.ListenAndServe()
}

// StartWithGracefulShutdown starts the server and blocks until SIGINT/SIGTERM
// or a serving error. It attempts a 10-second graceful shutdown on signal.
func (s *Server) StartWithGracefulShutdown() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := s.httpServer()
	s.server = srv
	errCh := make(chan error, 1)
	go func() {
		log.Printf("v-star server listening on %s", s.addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		stop()
		log.Println("shutting down gracefully...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return <-errCh
	}
}
