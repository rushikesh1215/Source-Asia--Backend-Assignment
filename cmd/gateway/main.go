package main

import (
	"Assignment/helper"
	"Assignment/internal"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)
func request(w http.ResponseWriter, r *http.Request) {
	
   helper.SendJSONSuccess(w,"Request Accepted",http.StatusOK)	
  
}

func main() {

    ratelimiter:=internal.NewRateLimiter(5,10 * time.Second)
	productStore:=internal.NewProductStore()
	
	router:= http.NewServeMux()
    

	router.HandleFunc("POST /request",ratelimiter.Middleware(request))
	router.HandleFunc("GET /stats/{id}",ratelimiter.StatsHandler)
	router.HandleFunc("POST /products/",productStore.ValidationMiddleware(productStore.AddProductHandler))
    router.HandleFunc("GET /products/",productStore.ListProductsHandler)
    router.HandleFunc("GET /products/{id}",productStore.GetProductHandler)
	router.HandleFunc("POST /products/{id}/media",productStore.AddMediaHandler)

	Port:=3000

	server:=&http.Server{
		Addr: fmt.Sprintf(":%d",Port),
		Handler: router,
	}

	shutdownSignal := make(chan os.Signal, 1)
	
	signal.Notify(shutdownSignal, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Printf("Server is starting on port %d ...",Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server error: %v\n", err)
		}
	}()

	<-shutdownSignal
	fmt.Println("\nShutdown signal received. Cleaning up...")

	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	
	if err := server.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	} else {
		fmt.Println("Server exited cleanly.")
	}
}