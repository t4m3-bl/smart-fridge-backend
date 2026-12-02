package main

import (
	"fmt"
	"os"
	worker "smart-fridge-backend/internal/app/notification-worker"
	"smart-fridge-backend/internal/config"
)

func main() {
	cfg, err := config.Load[config.NotificationWorker]()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "notification worker config:", err)
		os.Exit(1)
	}

	worker.New(&cfg).Run()
}
