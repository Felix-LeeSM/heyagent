package main

import (
	"context"
	"crypto/x509"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	"github.com/Felix-LeeSM/heyagent/web"
)

var revision = "dev"

func migrate() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.Open(ctx, os.Getenv("HEYAGENT_DATABASE_URL"))
	if err != nil {
		return false
	}
	defer pool.Close()
	return db.Migrate(ctx, pool) == nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "catalog" {
		if len(os.Args) != 4 || (os.Args[2] != "check" && os.Args[2] != "sync") || !syncCatalog(os.Args[3], os.Args[2] == "sync") {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		if len(os.Args) != 2 || !migrate() {
			slog.Error("database migration failed")
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--check-runtime" {
		roots, err := x509.SystemCertPool()
		if err != nil || roots.Equal(x509.NewCertPool()) {
			slog.Error("missing root certificates")
			os.Exit(1)
		}
		for _, zone := range []string{"Asia/Tokyo", "Europe/London", "America/New_York"} {
			if _, err := time.LoadLocation(zone); err != nil {
				slog.Error("missing timezone", "zone", zone)
				os.Exit(1)
			}
		}
		return
	}

	addr := os.Getenv("HEYAGENT_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	site := httpapi.Site{Local: os.Getenv("HEYAGENT_LOCAL_AUTH") == "1"}
	if site.Local {
		addr = "127.0.0.1:8080"
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := routes()
	var handler http.Handler = mux
	if url := os.Getenv("HEYAGENT_DATABASE_URL"); url != "" {
		connect, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		pool, err := db.Open(connect, url)
		cancel()
		if err != nil {
			slog.Error("database unavailable")
			os.Exit(1)
		}
		defer pool.Close()
		accounts := store.Store{Pool: pool}
		if len(os.Args) > 1 && os.Args[1] == "bootstrap" {
			if len(os.Args) != 2 || accounts.Bootstrap(context.Background(), os.Getenv("HEYAGENT_BOOTSTRAP_CODE")) != nil {
				slog.Error("bootstrap failed")
				os.Exit(1)
			}
			return
		}
		if site.Register(mux, accounts) != nil {
			slog.Error("authentication unavailable")
			os.Exit(1)
		}
		guarded := httpapi.API{Accounts: accounts}.GuardAdminPages(mux)
		handler, err = wrapLocalNoAuth(ctx, accounts, guarded)
		if err != nil {
			slog.Error("authentication unavailable")
			os.Exit(1)
		}
		if penpals(ctx, mux, accounts) != nil {
			slog.Error("authentication unavailable")
			os.Exit(1)
		}
	} else if len(os.Args) > 1 && os.Args[1] == "bootstrap" {
		os.Exit(1)
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           site.Protect(handler),
		ReadTimeout:       30 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "err", err)
	}
}

func routes() *http.ServeMux {
	mux := http.NewServeMux()
	web.Register(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Heyagent-Revision", revision)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte("ok"))
	})

	return mux
}
