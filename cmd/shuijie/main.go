package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"shuijie/internal/application"
	"shuijie/internal/config"
	"shuijie/internal/store"
	"shuijie/internal/transport"
	"shuijie/internal/worker"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	db := store.NewMemory()
	svc := application.New(db)
	srv := &http.Server{Addr: cfg.Addr, Handler: (transport.Server{Svc: svc}).Routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	esc := worker.Escalator{Service: svc, Interval: cfg.EscalationInterval}
	go esc.Run(ctx)
	go func() {
		log.Printf("水界 listening on %s", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	shutdown, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	_ = srv.Shutdown(shutdown)
}
