package service

import (
	"errors"
	"github.com/shiven-lohia/inventory-system/internal/domain"
	"github.com/shiven-lohia/inventory-system/internal/repository"
)

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

// var ProductStore = map[string]domain.Product{}

func (s *ProductService) CreateProduct(p domain.Product) (domain.Product, error) {

	if p.Name == "" {
		return domain.Product{}, errors.New("Name is required")
	}

	if p.Price <= 0 {
		return domain.Product{}, errors.New("Price must be greater than 0")
	}

	if p.Quantity < 0 {
		return domain.Product{}, errors.New("Quantity cannot be negative")
	}

	return s.repo.Create(p)
}

func (s *ProductService) GetAllProducts() ([]domain.Product, error) {
	return s.repo.GetAll()
}

func (s *ProductService) GetProductById(id string) (domain.Product, error) {
	return s.repo.GetByID(id)
}

func (s *ProductService) UpdateProduct(id string, p domain.Product) (domain.Product, error) {

	if p.Name == "" {
		return domain.Product{}, errors.New("name is required")
	}

	if p.Price <= 0 {
		return domain.Product{}, errors.New("price must be greater than 0")
	}

	if p.Quantity < 0 {
		return domain.Product{}, errors.New("quantity cannot be negative")
	}

	return s.repo.Update(id, p)
}

func (s *ProductService) DeleteProduct(id string) error {
	return s.repo.Delete(id)
}