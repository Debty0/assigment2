package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Week_2/internal/server"
	"Week_2/internal/store"
	"Week_2/internal/worker"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.NewServer(st)
	wrk := worker.NewWorker(5*time.Second, srv.Stats)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: srv.Handler(),
	}

	wrk.Start()

	go func() {
		fmt.Println("server listening on :8080")
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Printf("server error: %v\n", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	fmt.Println("\nshutdown signal received")
	wrk.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		fmt.Printf("shutdown error: %v\n", err)
	}

	fmt.Println("server stopped cleanly")
}
