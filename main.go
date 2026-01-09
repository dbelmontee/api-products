package main

import (
	"apiproducts/src/pb/products"
	"apiproducts/src/repository"
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
)

type server struct {
	products.ProductServiceServer
	productRepo *repository.ProductRepository
}

func (s *server) Create(ctx context.Context, product *products.Product) (*products.Product, error) {
	fmt.Printf("Received product to create: %+v\n", product)

	createdProduct, err := s.productRepo.Create(product)
	if err != nil {
		return product, fmt.Errorf("error creating product: %w", err)
	}
	return createdProduct, nil
}

func (s *server) FindAll(ctx context.Context, product *products.Product) (*products.ProductList, error) {
	fmt.Println("Received request to find all products")
	products, err := s.productRepo.FindAll()

	return products, err
}

func main() {

	fmt.Println("Starting gRPC Product Service...")
	srv := server{productRepo: &repository.ProductRepository{}}

	listener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalln("error on crate listener, error: ", err)
	}

	s := grpc.NewServer()
	products.RegisterProductServiceServer(s, &srv)

	if err := s.Serve(listener); err != nil {
		log.Fatalln("error on start gRPC server, error: ", err)
	}
}
