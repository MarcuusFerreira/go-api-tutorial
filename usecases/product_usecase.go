package usecases

import (
	"fmt"
	"go-api/model"
	"go-api/repository"
)

type ProductUseCase struct {
	productRepository repository.ProductRepository
}

func NewProductUseCase(productRepository repository.ProductRepository) ProductUseCase {
	return ProductUseCase{
		productRepository: productRepository,
	}
}

func (productUseCase *ProductUseCase) GetProducts() ([]model.Product, error) {
	return productUseCase.productRepository.GetProducts()
}

func (productUseCase *ProductUseCase) CreateProduct(product model.Product) (model.Product, error) {
	productId, err := productUseCase.productRepository.CreateProduct(product)

	if err != nil {
		fmt.Println(err)
		return model.Product{}, err
	}

	product.ID = productId

	return product, nil
}

func (productUseCase *ProductUseCase) GetProductById(id int) (*model.Product, error) {
	product, err := productUseCase.productRepository.GetProductById(id)

	if err != nil {
		return nil, err
	}

	return product, nil
}
