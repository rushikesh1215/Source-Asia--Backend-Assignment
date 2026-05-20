package main

import (
	"Assignment/internal"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)
func h(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w,"hello")

}
func main() {

    ratelimiter:=internal.NewRateLimiter(5,10 * time.Second)
	router:= http.NewServeMux()
	router.HandleFunc("/",ratelimiter.Middleware(h))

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