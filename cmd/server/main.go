package main

import (
	"gobase/pkg/logger"
	"log"
)

func main() {
	app, err := Initialize()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer func() {
		if err := app.Close(); err != nil {
			logger.Sugar.Errorf("Failed to close application: %v", err)
		}
	}()
	app.Run()
}
