package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-154/internal/service"
)

func main() {
	address := flag.String("addr", "127.0.0.1:21254", "")
	dataDir := flag.String("data", "./data", "")
	flag.Parse()
	root, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	system, err := service.NewSystem(root, *dataDir)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *address, Handler: system.API, ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() {
		failed <- server.ListenAndServe()
	}()
	select {
	case <-root.Done():
	case err := <-failed:
		if err != nil && err != http.ErrServerClosed {
			log.Print(err)
		}
	}
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)
	if err := system.Shutdown(); err != nil {
		log.Print(err)
	}
}
