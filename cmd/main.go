package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ghostapply/api"
	"ghostapply/notifier"
	"ghostapply/scheduler"
	"ghostapply/store"
)

func main() {
	dbPath := env("DB_PATH", "ghostapply.db")
	addr := env("ADDR", ":8080")

	db, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer db.Close()

	broadcast := notifier.NewBroadcaster()
	sched := scheduler.New(db, broadcast)
	router := api.NewRouter(db, sched, broadcast)

	srv := &http.Server{Addr: addr, Handler: router}

	go func() {
		log.Printf("GhostApply backend listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	sched.Stop()
	srv.Shutdown(ctx)
	log.Println("Done.")
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
