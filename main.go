package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"server-agent/executor"
	"server-agent/poller"
)

func main() {
	inputFile := "./commands.json"
	archiveFile := "./archive.json"
	pollInterval := 2 * time.Second

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmdExecutor := executor.New()

	var reader poller.CommandReader
	var err error
	reader, err = poller.NewFilePoller(inputFile, archiveFile, pollInterval, cmdExecutor)
	if err != nil {
		log.Fatalf("Error during agent initialization: %v", err)
	}

	log.Println("=== Server Agent is started (press Ctrl+C to stop) ===")
	log.Println("Possible system commands: status, time, hostname, whoami, pwd, files, disk, uptime")

	if err := reader.Start(ctx); err != nil {
		log.Fatalf("The agent stops with error: %v", err)
	}

	log.Println("=== Server Agent ends successfully ===")
}
