package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/service"
)

func displayBanner() {
	banner := `
 _               ____                  _          
| |    _____  __/ ___|  ___ _ ____   _(_) ___ ___ 
| |   / _ \ \/ /\___ \ / _ \ '__\ \ / / |/ __/ _ \
| |__|  __/>  <  ___) |  __/ |   \ V /| | (_|  __/
|_____\___/_/\_\|____/ \___|_|    \_/ |_|\___\___|

`
	fmt.Print(banner)
}

func main() {
	displayBanner()

	// load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Println("Configuration loaded.")

	log.Printf("Starting service...")

	// create service
	svc, err := service.NewLexService(cfg)
	if err != nil {
		log.Fatalf("Failed to create service: %v", err)
	}
	defer svc.Close()

	// handle shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down...")
		svc.Close()
		os.Exit(0)
	}()

	// Start service
	if err := svc.Start(); err != nil {
		log.Fatalf("Service error: %v", err)
	}
}
