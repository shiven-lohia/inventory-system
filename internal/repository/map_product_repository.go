package repository

import (
	"errors"

	"github.com/shiven-lohia/inventory-system/internal/domain"
)

type MapProductRepository struct {
	store map[string]domain.Product
}

func NewMapProductRepository() *MapProductRepository {
	return &MapProductRepository{
		store: make(map[string]domain.Product),
	}
}

func (r *MapProductRepository) Create(product domain.Product) (domain.Product, error) {
	r.store[product.ID] = product
	return product, nil
}

func (r *MapProductRepository) GetAll() ([]domain.Product, error) {
	products := []domain.Product{}

	for _, p := range r.store {
		products = append(products, p)
	}

	return products, nil
}

func (r *MapProductRepository) GetByID(id string) (domain.Product, error) {
	product, exists := r.store[id]

	if !exists {
		return domain.Product{}, errors.New("product not found")
	}

	return product, nil
}

func (r *MapProductRepository) Update(id string, product domain.Product) (domain.Product, error) {
	_, exists := r.store[id]

	if !exists {
		return domain.Product{}, errors.New("product not found")
	}

	product.ID = id
	r.store[id] = product

	return product, nil
}

func (r *MapProductRepository) Delete(id string) error {
	_, exists := r.store[id]

	if !exists {
		return errors.New("product not found")
	}

	delete(r.store, id)
	return nil
}