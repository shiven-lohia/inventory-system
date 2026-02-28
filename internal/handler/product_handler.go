package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/shiven-lohia/inventory-system/internal/domain"
	"github.com/shiven-lohia/inventory-system/internal/service"
)

func ProductsHandler(w http.ResponseWriter, r *http.Request) {

	if strings.HasPrefix(r.URL.Path, "/products/") {

		switch r.Method {

		case http.MethodGet:
			GetProductByIDHandler(w, r)

		case http.MethodPut:
			UpdateProductHandler(w, r)

		case http.MethodDelete:
			DeleteProductHandler(w, r)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}

		return
	}

	switch r.Method {

	case http.MethodGet:
		GetProductHandler(w, r)

	case http.MethodPost:
		CreateProductHandler(w, r)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func GetProductHandler(w http.ResponseWriter, r *http.Request) {
	products := service.GetAllProducts()

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(products)
}

func CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	var product domain.Product

	err := json.NewDecoder(r.Body).Decode(&product)
	if(err!=nil) {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	createdProduct, err := service.CreateProduct(product)
	if(err!=nil) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdProduct)
}

func GetProductByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/products/")
	product, exists := service.GetProductById(id)

	if(!exists) {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/products/")

	var product domain.Product

	err := json.NewDecoder(r.Body).Decode(&product)
	if(err!=nil) {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	updatedProduct, err := service.UpdateProduct(id, product)
	if(err!=nil) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedProduct)
}

func DeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/products/")

	err := service.DeleteProduct(id)
	if(err!=nil) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}