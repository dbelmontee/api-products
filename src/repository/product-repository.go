package repository

import (
	"apiproducts/src/pb/products"
	"fmt"
	"os"

	"google.golang.org/protobuf/proto"
)

type ProductRepository struct {
	// Add necessary fields, e.g., database connection
}

const fileName string = "products.txt"

func (pr *ProductRepository) loadData() (*products.ProductList, error) {
	products := products.ProductList{}

	data, err := os.ReadFile(fileName)
	if err != nil {
		return &products, fmt.Errorf("error reading file: %w", err)
	}

	err = proto.Unmarshal(data, &products)
	if err != nil {
		return &products, fmt.Errorf("error unmarshaling data: %w", err)
	}
	return &products, nil
}

func (pr *ProductRepository) saveData(products *products.ProductList) error {
	data, err := proto.Marshal(products)
	if err != nil {
		return fmt.Errorf("error marshaling data: %w", err)
	}

	err = os.WriteFile(fileName, data, 0644)
	if err != nil {
		return fmt.Errorf("error writing file: %w", err)
	}

	return nil
}

func (pr *ProductRepository) Create(product *products.Product) (*products.Product, error) {
	products, err := pr.loadData()
	if err != nil {
		return product, err
	}

	product.Id = int32(len(products.Products) + 1)
	products.Products = append(products.Products, product)

	err = pr.saveData(products)
	return product, err
}

func (pr *ProductRepository) FindAll() (*products.ProductList, error) {
	return pr.loadData()
}
