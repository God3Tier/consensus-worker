package main

import (
	"consensus/src/controller"
	"consensus/src/handler"
	"consensus/src/model"
	"consensus/src/natsqueue"
	"consensus/src/worker"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type envConfig struct {
	NatsQueueAddr string
	ServerIpAddr  string
}

func initEnv() envConfig {
	return envConfig{
		NatsQueueAddr: os.Getenv("NATS_QUEUE_ADDR"),
		ServerIpAddr:  fmt.Sprintf("%s:%s", os.Getenv("SERVER_IP_ADDR"), os.Getenv("PORT_NUMBER")),
	}
}

func registerRoutes(mux *http.ServeMux, handler handler.Handler) {
	mux.HandleFunc("POST /schedule", handler.RegisterSchedule)
	mux.HandleFunc("GET /state", handler.GetState)
}

func main() {
	config := initEnv()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	metadataChan := make(chan model.Metadata)
	sub, writer, err := natsqueue.InitQueue(config.NatsQueueAddr, metadataChan)

	if err != nil {
		fmt.Printf("\n\n\n\nUNable to connect to %s\n\n\n\n", config.NatsQueueAddr)
		panic(err)
	}

	worker := worker.New(metadataChan, ctx, writer)
	controller := controller.New(worker, ctx)
	handler := handler.New(controller)

	mux := http.NewServeMux()
	registerRoutes(mux, handler)

	loggedMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Incoming request: %s %s", r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
	})

	svc := &http.Server{
		Addr:              config.ServerIpAddr,
		Handler:           loggedMux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Second,
	}

	go func() {
		fmt.Printf("Listening to server on %s\n", svc.Addr)
		if err := svc.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	fmt.Println("Shutting down server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := svc.Shutdown(shutdownCtx); err != nil {
		log.Fatal(err)
	}

	err = sub.Unsubscribe()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Server shutdown")
}
