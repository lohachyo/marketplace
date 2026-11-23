package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"marketplace/internal/model"
	"marketplace/internal/pkg/validator"
	"marketplace/internal/store"
)

type ProductService struct {
	products *store.ProductStore
}

func NewProductService(products *store.ProductStore) *ProductService {
	return &ProductService{products: products}
}

func (s *ProductService) Create(ctx context.Context, sellerID uuid.UUID, req model.CreateProductRequest) (*model.Product, error) {
	if err := validator.ValidateProduct(req.Title, req.Price); err != nil {
		return nil, err
	}
	p := &model.Product{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		Price:       req.Price,
		CategoryID:  req.CategoryID,
		SellerID:    sellerID,
	}
	if err := s.products.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductService) Get(ctx context.Context, id uuid.UUID) (*model.Product, error) {
	p, err := s.products.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	imgs, err := s.products.GetImages(ctx, id)
	if err != nil {
		return nil, err
	}
	p.Images = imgs
	return p, nil
}

func (s *ProductService) Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, req model.UpdateProductRequest) (*model.Product, error) {
	p, err := s.products.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.SellerID != userID {
		return nil, store.ErrForbidden
	}
	if req.Title != nil {
		p.Title = *req.Title
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.CategoryID != nil {
		p.CategoryID = req.CategoryID
	}
	if err := validator.ValidateProduct(p.Title, p.Price); err != nil {
		return nil, err
	}
	if err := s.products.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductService) Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	p, err := s.products.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if p.SellerID != userID {
		return store.ErrForbidden
	}
	return s.products.Delete(ctx, id)
}

func (s *ProductService) List(ctx context.Context, f model.ProductFilter) (*model.PaginatedResponse, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 20
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	products, total, err := s.products.List(ctx, f)
	if err != nil {
		return nil, err
	}

	// Attach images
	for i := range products {
		imgs, err := s.products.GetImages(ctx, products[i].ID)
		if err != nil {
			return nil, err
		}
		products[i].Images = imgs
	}

	return &model.PaginatedResponse{
		Data:    products,
		Total:   total,
		Limit:   f.Limit,
		Offset:  f.Offset,
		HasMore: f.Offset+f.Limit < total,
	}, nil
}

func (s *ProductService) ListBySeller(ctx context.Context, sellerID uuid.UUID) ([]model.Product, error) {
	return s.products.ListBySeller(ctx, sellerID)
}

// --- Images ---

func (s *ProductService) AddImage(ctx context.Context, userID uuid.UUID, productID uuid.UUID, url string) (*model.Image, error) {
	p, err := s.products.GetByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	if p.SellerID != userID {
		return nil, store.ErrForbidden
	}
	img := &model.Image{
		ID:        uuid.New(),
		ProductID: productID,
		URL:       url,
	}
	if err := s.products.AddImage(ctx, img); err != nil {
		return nil, err
	}
	return img, nil
}

func (s *ProductService) DeleteImage(ctx context.Context, userID uuid.UUID, imageID uuid.UUID) error {
	img, err := s.products.GetImage(ctx, imageID)
	if err != nil {
		return err
	}
	p, err := s.products.GetByID(ctx, img.ProductID)
	if err != nil {
		return err
	}
	if p.SellerID != userID {
		return store.ErrForbidden
	}
	return s.products.DeleteImage(ctx, imageID)
}