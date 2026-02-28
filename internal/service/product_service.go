package service

import (
	"errors"
	"github.com/shiven-lohia/inventory-system/internal/domain"
)

var ProductStore = map[string]domain.Product{}

func CreateProduct(p domain.Product) (domain.Product, error) {

	if p.Name == "" {
		return domain.Product{}, errors.New("Name is required")
	}

	if p.Price <= 0 {
		return domain.Product{}, errors.New("Price must be greater than 0")
	}

	if p.Quantity < 0 {
		return domain.Product{}, errors.New("Quantity cannot be negative")
	}

	ProductStore[p.ID] = p
	return p,nil
}

func GetAllProducts() []domain.Product {

	products := []domain.Product{}

	for _, product := range ProductStore {
		products = append(products, product)
	}

	return products
}

func GetProductById(id string) (domain.Product, bool) {

	product, exists := ProductStore[id]

	return product, exists
}

func UpdateProduct(id string, p domain.Product) (domain.Product, error) {
	_, exists := ProductStore[id]

	if(!exists) {
		return domain.Product{}, errors.New("Product not found")
	}

	p.ID = id
	ProductStore[id] = p

	return p, nil
}

func DeleteProduct(id string) error {
	_, exists := ProductStore[id]

	if(!exists) {
		return errors.New("Product not found")
	}

	delete(ProductStore, id)

	return nil
}