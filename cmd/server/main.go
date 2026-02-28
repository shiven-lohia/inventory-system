package main

import (
	"net/http"

	"github.com/rs/zerolog/log"

	"github.com/shiven-lohia/inventory-system/internal/handler"
	"github.com/shiven-lohia/inventory-system/internal/middleware"
	"github.com/shiven-lohia/inventory-system/internal/repository"
	"github.com/shiven-lohia/inventory-system/internal/service"
)

func main() {
	// http.HandleFunc("/hello-world", handler.HelloHandler)

	// http.HandleFunc("/products/", handler.ProductsHandler)
	// http.HandleFunc("/products", handler.ProductsHandler)

	repo := repository.NewMapProductRepository()
	productService := service.NewProductService(repo)
	productHandler := handler.NewProductHandler(productService)
	
	mux := http.NewServeMux()
	
	mux.HandleFunc("/hello-world", handler.HelloHandler)
	mux.HandleFunc("/products", productHandler.ProductsHandler)
	mux.HandleFunc("/products/", productHandler.ProductsHandler)
	
	loggedMux := middleware.LoggingMiddleware(mux)
	
	log.Info().Msg("Server starting on :8080")

	err := http.ListenAndServe(":8080", loggedMux)
	if err != nil {
		log.Fatal().Err(err).Msg("Server failed to start")
	}
}
