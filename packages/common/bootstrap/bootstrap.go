package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/luke-h1/ledger/packages/common/config"
	"github.com/luke-h1/ledger/packages/common/otelx"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"google.golang.org/grpc"
)

type Options struct {
	Name     string
	Server   *grpc.Server
	Mount    func(chi.Router)
	HTTPAddr string
	GRPCAddr string
}

func Run(opts Options) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if opts.HTTPAddr == "" {
		opts.HTTPAddr = config.GetEnv("HTTP_ADDR", ":8080")
	}

	if opts.GRPCAddr == "" {
		opts.GRPCAddr = config.GetEnv("GRPC_ADDR", ":9090")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	shutdownTrace := otelx.Init(ctx, opts.Name)

	defer func() { _ = shutdownTrace(context.Background()) }()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"` + opts.Name + `"}`))
	})

	r.Handle("/metrics", promhttp.Handler())
	if opts.Mount != nil {
		opts.Mount(r)
	}

	httpSrv := &http.Server{Addr: opts.HTTPAddr, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	errChan := make(chan error, 2)

	go func() {
		slog.Info("http listening", "service", opts.Name, "addr", opts.HTTPAddr)
		errChan <- httpSrv.ListenAndServe()
	}()

	if opts.Server != nil {
		listen, err := net.Listen("tcp", opts.GRPCAddr)
		if err != nil {
			slog.Error("grpc listen", "err", err.Error())
			os.Exit(1)
		}

		go func() {
			slog.Info("grpc listening", "service", opts.Name, "addr", opts.GRPCAddr)
			errChan <- opts.Server.Serve(listen)
		}()
	}

	select {
	case <-ctx.Done():
	case err := <-errChan:
		if err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, grpc.ErrServerStopped) {
			slog.Error("server", "err", err.Error())
			os.Exit(1)
		}
	}

	shutdownCx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = httpSrv.Shutdown(shutdownCx)
	if opts.Server != nil {
		opts.Server.GracefulStop()
	}
}
