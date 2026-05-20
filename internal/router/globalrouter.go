package router

import (
	"Assignment/internal"
	"Assignment/internal/handler"
	"net/http"
	"time"
)

func NewRouter() *http.ServeMux {
	ratelimiter:=internal.NewRateLimiter(4, 60*time.Second)
    productStore:=handler.NewProductStore()
	
	router:= http.NewServeMux()
    
	router.HandleFunc("POST /request",ratelimiter.Middleware(handler.Request))
	router.HandleFunc("GET /stats/{id}",ratelimiter.StatsHandler)
	router.HandleFunc("POST /api/v1/products",productStore.ValidationMiddleware(productStore.AddProductHandler))
    router.HandleFunc("GET /api/v1/products/",productStore.ListProductsHandler)
    router.HandleFunc("GET /api/v1/products/{id}",productStore.GetProductHandler)
	router.HandleFunc("POST /api/v1/products/{id}/media",productStore.AddMediaHandler)
    
	return router
}