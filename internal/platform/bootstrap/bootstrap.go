package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/luke-h1/ledger/internal/platform/config"
	"github.com/luke-h1/ledger/internal/platform/db"
	"github.com/luke-h1/ledger/internal/platform/grpcx"
	"github.com/luke-h1/ledger/internal/platform/otelx"
	"github.com/luke-h1/ledger/internal/platform/redisclient"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"gorm.io/gorm"
)

const (
	shutdownTimeout   = 10 * time.Second
	readyCheckTimeout = 2 * time.Second
	idleTimeout       = 2 * time.Minute
)

var (
	httpRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_server_requests_total",
		Help: "HTTP requests handled, by route pattern, method and status",
	}, []string{"route", "method", "status"})
	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_server_request_duration_seconds",
		Help:    "HTTP request latency",
		Buckets: prometheus.DefBuckets,
	}, []string{"route", "method"})
)

type Check func(context.Context) error

type Options struct {
	Name     string
	Register func(*grpc.Server)
	Mount    func(chi.Router)
	Workers  []func(context.Context)
	Ready    []Check
}

func init() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
}

func Fatal(msg string, err error, args ...any) {
	slog.Error(msg, append(args, "err", err.Error())...)
	os.Exit(1)
}

func Dial(addrKey string) *grpc.ClientConn {
	conn, err := grpcx.Dial(config.String(addrKey), config.String("SERVICE_TOKEN"))
	if err != nil {
		Fatal("dial", err, "key", addrKey)
	}
	return conn
}

func OpenDB(urlKey, schema string) *gorm.DB {
	gdb, err := db.Open(context.Background(), config.String(urlKey), schema, config.Int("DB_MAX_OPEN_CONNS"))
	if err != nil {
		Fatal("db", err, "schema", schema)
	}
	return gdb
}

func OpenRedis() redis.UniversalClient {
	addrs := config.List("REDIS_ADDR")
	if len(addrs) == 0 {
		Fatal("redis", errors.New("REDIS_ADDR is not set"))
	}
	return redisclient.Open(addrs)
}

func Run(opts Options) {
	if err := run(opts); err != nil {
		Fatal("server", err, "service", opts.Name)
	}
}

func run(opts Options) error {
	httpAddr := config.String("HTTP_ADDR")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	shutdownTrace := otelx.Init(ctx, opts.Name)
	defer func() { _ = shutdownTrace(context.Background()) }()

	var draining atomic.Bool
	httpSrv := &http.Server{
		Addr:              httpAddr,
		Handler:           otelhttp.NewHandler(router(opts, &draining), opts.Name),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       idleTimeout,
	}
	errChan := make(chan error, 2)

	go func() {
		slog.Info("http listening", "service", opts.Name, "addr", httpAddr)
		errChan <- httpSrv.ListenAndServe()
	}()

	var grpcSrv *grpc.Server
	var healthSrv *health.Server
	if opts.Register != nil {
		grpcAddr := config.String("GRPC_ADDR")
		grpcSrv = grpcx.NewServer(config.String("SERVICE_TOKEN"))
		opts.Register(grpcSrv)
		healthSrv = health.NewServer()
		healthpb.RegisterHealthServer(grpcSrv, healthSrv)

		var lc net.ListenConfig
		listener, err := lc.Listen(ctx, "tcp", grpcAddr)
		if err != nil {
			_ = httpSrv.Close()
			return err
		}
		go func() {
			slog.Info("grpc listening", "service", opts.Name, "addr", grpcAddr)
			errChan <- grpcSrv.Serve(listener)
		}()
	}

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	defer cancelWorkers()
	var workers sync.WaitGroup
	for _, work := range opts.Workers {
		workers.Go(func() { work(workerCtx) })
	}

	var runErr error
	select {
	case <-ctx.Done():
		slog.Info("shutting down", "service", opts.Name)
	case err := <-errChan:
		if err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, grpc.ErrServerStopped) {
			runErr = err
		}
	}

	draining.Store(true)
	if grpcSrv != nil {
		healthSrv.Shutdown()
	}
	cancelWorkers()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
	if grpcSrv != nil {
		stopGRPC(shutdownCtx, grpcSrv)
	}
	waitWorkers(shutdownCtx, &workers, opts.Name)
	return runErr
}

func stopGRPC(ctx context.Context, srv *grpc.Server) {
	done := make(chan struct{})
	go func() {
		srv.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		srv.Stop()
	}
}

func waitWorkers(ctx context.Context, workers *sync.WaitGroup, name string) {
	done := make(chan struct{})
	go func() {
		workers.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		slog.Warn("workers did not stop before the shutdown timeout", "service", name)
	}
}

func router(opts Options, draining *atomic.Bool) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(observe)

	health := []byte(`{"status":"ok","service":"` + opts.Name + `"}`)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(health)
	})
	r.Get("/readyz", readyHandler(opts, draining))
	r.Handle("/metrics", promhttp.Handler())
	if opts.Mount != nil {
		opts.Mount(r)
	}
	return r
}

func readyHandler(opts Options, draining *atomic.Bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if draining.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"draining"}`))
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), readyCheckTimeout)
		defer cancel()
		for _, check := range opts.Ready {
			if err := check(ctx); err != nil {
				slog.WarnContext(ctx, "not ready", "service", opts.Name, "err", err.Error())
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"status":"unavailable"}`))
				return
			}
		}
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	}
}

func observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		route := chi.RouteContext(r.Context()).RoutePattern()
		if route == "" {
			route = "unmatched"
		}
		httpRequests.WithLabelValues(route, r.Method, strconv.Itoa(ww.Status())).Inc()
		httpDuration.WithLabelValues(route, r.Method).Observe(time.Since(start).Seconds())
	})
}

func Drain(name string, every time.Duration, batch func(context.Context) (int64, error)) func(context.Context) {
	return func(ctx context.Context) {
		tick := time.NewTicker(every)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			for ctx.Err() == nil {
				n, err := batch(ctx)
				if err != nil {
					if ctx.Err() == nil {
						slog.WarnContext(ctx, "drain", "job", name, "err", err.Error())
					}
					break
				}
				if n == 0 {
					break
				}
			}
		}
	}
}
