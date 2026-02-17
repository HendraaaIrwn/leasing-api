package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	accountapp "github.com/hendra/honda-api-v1/internal/account/application"
	accountdelivery "github.com/hendra/honda-api-v1/internal/account/delivery/http"
	accountmemory "github.com/hendra/honda-api-v1/internal/account/infrastructure/memory"
	dashboardapp "github.com/hendra/honda-api-v1/internal/dashboard/application"
	dashboarddelivery "github.com/hendra/honda-api-v1/internal/dashboard/delivery/http"
	dealerapp "github.com/hendra/honda-api-v1/internal/dealer/application"
	dealerdelivery "github.com/hendra/honda-api-v1/internal/dealer/delivery/http"
	dealermemory "github.com/hendra/honda-api-v1/internal/dealer/infrastructure/memory"
	financeapp "github.com/hendra/honda-api-v1/internal/finance/application"
	financedelivery "github.com/hendra/honda-api-v1/internal/finance/delivery/http"
	inboxapp "github.com/hendra/honda-api-v1/internal/inbox/application"
	inboxdelivery "github.com/hendra/honda-api-v1/internal/inbox/delivery/http"
	leasingapp "github.com/hendra/honda-api-v1/internal/leasing/application"
	leasingdelivery "github.com/hendra/honda-api-v1/internal/leasing/delivery/http"
	masterapp "github.com/hendra/honda-api-v1/internal/master/application"
	masterdelivery "github.com/hendra/honda-api-v1/internal/master/delivery/http"
	mastermemory "github.com/hendra/honda-api-v1/internal/master/infrastructure/memory"
	"github.com/hendra/honda-api-v1/internal/platform/auth"
	"github.com/hendra/honda-api-v1/internal/platform/clock"
	"github.com/hendra/honda-api-v1/internal/platform/config"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	"github.com/hendra/honda-api-v1/internal/platform/middleware"
	"github.com/hendra/honda-api-v1/internal/platform/web"
	storageapp "github.com/hendra/honda-api-v1/internal/storage/application"
	storagedelivery "github.com/hendra/honda-api-v1/internal/storage/delivery/http"
	storagestub "github.com/hendra/honda-api-v1/internal/storage/infrastructure/stub"
)

func main() {
	cfg := config.Load()

	accountRepo := accountmemory.NewStore()
	masterRepo := mastermemory.NewStore()
	dealerRepo := dealermemory.NewStore()
	storageSigner := storagestub.NewSigner("", "", 900)

	tokens := auth.NewService(cfg.JWTSecret)
	accountService := accountapp.NewService(accountRepo, accountRepo, tokens, clock.SystemClock{}, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	masterService := masterapp.NewService(masterRepo, clock.SystemClock{})
	dealerService := dealerapp.NewService(dealerRepo)
	leasingService := leasingapp.NewService(dealerRepo)
	financeService := financeapp.NewService(dealerRepo)
	inboxService := inboxapp.NewService(dealerRepo)
	dashboardService := dashboardapp.NewService(dealerRepo)
	storageService := storageapp.NewService(storageSigner)

	accountHandler := accountdelivery.NewHandler(accountService)
	masterHandler := masterdelivery.NewHandler(masterService)
	dealerHandler := dealerdelivery.NewHandler(dealerService)
	leasingHandler := leasingdelivery.NewHandler(leasingService)
	financeHandler := financedelivery.NewHandler(financeService)
	inboxHandler := inboxdelivery.NewHandler(inboxService)
	dashboardHandler := dashboarddelivery.NewHandler(dashboardService)
	storageHandler := storagedelivery.NewHandler(storageService)

	router := web.NewRouter()
	accountHandler.RegisterRoutes(router)
	masterHandler.RegisterRoutes(router)
	dealerHandler.RegisterRoutes(router)
	leasingHandler.RegisterRoutes(router)
	financeHandler.RegisterRoutes(router)
	inboxHandler.RegisterRoutes(router)
	dashboardHandler.RegisterRoutes(router)
	storageHandler.RegisterRoutes(router)
	router.Register(http.MethodGet, "/healthz", true, "", healthHandler)
	router.Register(http.MethodGet, "/readyz", true, "", readyHandler)

	stack := web.Chain(
		router,
		middleware.Recovery,
		middleware.RequestID(cfg.DefaultRequestID),
		middleware.Authz(tokens, router),
	)
	handlerWithPrefix := mountWithPrefix(cfg.APIPrefix, stack)

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      handlerWithPrefix,
		ReadTimeout:  time.Duration(cfg.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	shutdownDone := make(chan struct{})
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("shutdown error: %v", err)
		}
		close(shutdownDone)
	}()

	log.Printf("starting api server at %s", cfg.Address)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen server: %v", err)
	}
	<-shutdownDone
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	httpx.OK(w, "ok", map[string]string{"status": "ok"})
}

func readyHandler(w http.ResponseWriter, _ *http.Request) {
	httpx.OK(w, "ready", map[string]string{"status": "ready"})
}

func mountWithPrefix(prefix string, handler http.Handler) http.Handler {
	clean := strings.TrimSpace(prefix)
	if clean == "" || clean == "/" {
		return handler
	}
	if !strings.HasPrefix(clean, "/") {
		clean = "/" + clean
	}
	clean = strings.TrimSuffix(clean, "/")

	mux := http.NewServeMux()
	mux.Handle(clean+"/", http.StripPrefix(clean, handler))
	mux.Handle(clean, http.StripPrefix(clean, handler))
	return mux
}
