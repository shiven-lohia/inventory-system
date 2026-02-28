package main

import (
	"net/http"

	"github.com/rs/zerolog/log"

	"github.com/shiven-lohia/inventory-system/internal/handler"
	"github.com/shiven-lohia/inventory-system/internal/middleware"
)

func main() {
	// http.HandleFunc("/hello-world", handler.HelloHandler)

	// http.HandleFunc("/products/", handler.ProductsHandler)
	// http.HandleFunc("/products", handler.ProductsHandler)

	
	mux := http.NewServeMux()
	
	mux.HandleFunc("/hello-world", handler.HelloHandler)
	mux.HandleFunc("/products", handler.ProductsHandler)
	mux.HandleFunc("/products/", handler.ProductsHandler)
	
	loggedMux := middleware.LoggingMiddleware(mux)
	
	log.Info().Msg("Server starting on :8080")

	err := http.ListenAndServe(":8080", loggedMux)
	if err != nil {
		log.Fatal().Err(err).Msg("Server failed to start")
	}
}
