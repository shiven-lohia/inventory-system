package repository

import "github.com/shiven-lohia/inventory-system/internal/domain"

type ProductRepository interface {
	Create(product domain.Product) (domain.Product, error)
	GetAll() ([]domain.Product, error)
	GetByID(id string) (domain.Product, error)
	Update(id string, product domain.Product) (domain.Product, error)
	Delete(id string) error
}