package main

import (
	"fmt"
	"os"
	"smart-fridge-backend/internal/app/api"
	"smart-fridge-backend/internal/config"
)

func main() {
	cfg, err := config.Load[config.API]()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "api config:", err)
		os.Exit(1)
	}

	api.New(&cfg).Run()
}
