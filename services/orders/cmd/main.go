package main

import (
	"LyceumGo/pkg/logger"
	"LyceumGo/services/orders/internal/app"
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	//
	//loggerZap := logger.NewLogger("logger")
	//application, err := app.NewApp(loggerZap)
	//if err != nil {
	//	loggerZap.Fatal(err.Error())
	//}
	//
	////channel for signals
	//sigChan := make(chan os.Signal, 1)
	//ctx, stop := signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	//log.Println("Application started")
	//go application.Run()
	//
	//time.Sleep(1 * time.Second)
	//
	//go application.RestAPI_proxy()
	//
	//<-sigChan
	//log.Println("Application stopped")
	//application.Stop()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stop()

	logger := logger.NewLogger("logger")

	application, err := app.NewApp(logger, ctx)
	if err != nil {
		log.Fatalf("Creating app error: %v", err)
	}
	log.Printf("Application created")
	errCh := make(chan error, 1)
	go func() {
		errCh <- application.Run()
	}()

	time.Sleep(1 * time.Second)
	go application.RestAPI_proxy(ctx)

	select {
	case <-ctx.Done():
		log.Println("Recieved interrupt signal for shutdown")
	case err := <-errCh:
		if err != nil {
			log.Fatalf("Application shutdown error: %v", err)
		}
	}

	log.Println("Starting shutdown...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	// TODO указать в env или где нибудь время на таймаут

	defer shutdownCancel()

	if err := application.Close(shutdownCtx); err != nil {
		log.Printf("Error closing application in main(): %v", err)
	}

	log.Println("Server Stopped")
}
