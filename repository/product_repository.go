package repository

import (
	"database/sql"
	"fmt"
	"go-api/model"
)

type ProductRepository struct {
	connection *sql.DB
}

func NewProductRepository(connection *sql.DB) ProductRepository {
	return ProductRepository{
		connection: connection,
	}
}

func (productRepository *ProductRepository) GetProducts() ([]model.Product, error) {
	query := "SELECT ID, PRODUCT_NAME, PRICE FROM PRODUCT"
	rows, err := productRepository.connection.Query(query)
	if err != nil {
		fmt.Println(err)
		return []model.Product{}, err
	}

	var productsList []model.Product
	var productObj model.Product

	for rows.Next() {
		err := rows.Scan(
			&productObj.ID,
			&productObj.Name,
			&productObj.Price,
		)

		if err != nil {
			fmt.Println(err)
			return []model.Product{}, err
		}

		productsList = append(productsList, productObj)
	}

	rows.Close()

	return productsList, nil

}

func (productRepository *ProductRepository) CreateProduct(product model.Product) (int, error) {
	var id int

	query, err := productRepository.connection.Prepare("INSERT INTO PRODUCT " +
		" (PRODUCT_NAME, PRICE) " +
		" VALUES ($1, $2) RETURNING ID ")

	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	err = query.QueryRow(product.Name, product.Price).Scan(&id)

	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	query.Close()

	return id, nil
}

func (productRepository *ProductRepository) GetProductById(id int) (*model.Product, error) {
	query, err := productRepository.connection.Prepare("SELECT ID, PRODUCT_NAME, PRICE FROM PRODUCT WHERE ID = $1")

	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	var product model.Product

	err = query.QueryRow(id).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &product, nil
}
