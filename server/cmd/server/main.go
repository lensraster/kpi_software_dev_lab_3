package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	appserver "kpi_software_dev_lab_3/server/internal/server"
)

// main запускає TCP-сервер і забезпечує коректне завершення по SIGINT/SIGTERM.
func main() {
	addr := ":9090"
	srv := appserver.New(addr)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("server started on %s", addr)
	if err := srv.Start(ctx); err != nil {
		log.Printf("server error: %v", err)
		os.Exit(1)
	}
	log.Printf("server stopped")
}

