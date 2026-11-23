package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"marketplace/internal/model"
)

var ErrProductNotFound = errors.New("product not found")
var ErrForbidden = errors.New("forbidden")

type ProductStore struct {
	pool *pgxpool.Pool
}

func NewProductStore(pool *pgxpool.Pool) *ProductStore {
	return &ProductStore{pool: pool}
}

func (s *ProductStore) Create(ctx context.Context, p *model.Product) error {
	query := `INSERT INTO products (id, title, description, price, category_id, seller_id)
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING created_at`
	err := s.pool.QueryRow(ctx, query, p.ID, p.Title, p.Description, p.Price, p.CategoryID, p.SellerID).
		Scan(&p.CreatedAt)
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

func (s *ProductStore) GetByID(ctx context.Context, id uuid.UUID) (*model.Product, error) {
	p := &model.Product{}
	query := `SELECT p.id, p.title, p.description, p.price, p.category_id, p.seller_id, p.created_at
	          FROM products p WHERE p.id = $1`
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Title, &p.Description, &p.Price, &p.CategoryID, &p.SellerID, &p.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	return p, nil
}

func (s *ProductStore) Update(ctx context.Context, p *model.Product) error {
	query := `UPDATE products SET title = $1, description = $2, price = $3, category_id = $4
	          WHERE id = $5`
	tag, err := s.pool.Exec(ctx, query, p.Title, p.Description, p.Price, p.CategoryID, p.ID)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

func (s *ProductStore) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

func (s *ProductStore) List(ctx context.Context, f model.ProductFilter) ([]model.Product, int, error) {
	var args []interface{}
	var conditions []string
	argIdx := 1

	if f.Search != "" {
		conditions = append(conditions, fmt.Sprintf("p.title ILIKE $%d", argIdx))
		args = append(args, "%"+f.Search+"%")
		argIdx++
	}
	if f.CategoryID != nil {
		conditions = append(conditions, fmt.Sprintf("p.category_id = $%d", argIdx))
		args = append(args, *f.CategoryID)
		argIdx++
	}
	if f.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("p.price >= $%d", argIdx))
		args = append(args, *f.MinPrice)
		argIdx++
	}
	if f.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("p.price <= $%d", argIdx))
		args = append(args, *f.MaxPrice)
		argIdx++
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count
	countQuery := "SELECT COUNT(*) FROM products p " + where
	var total int
	if err := s.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	// Order
	order := "ORDER BY p.created_at DESC"
	switch f.SortBy {
	case "price_asc":
		order = "ORDER BY p.price ASC"
	case "price_desc":
		order = "ORDER BY p.price DESC"
	case "date_asc":
		order = "ORDER BY p.created_at ASC"
	case "date_desc", "":
		order = "ORDER BY p.created_at DESC"
	}

	// Data
	dataQuery := fmt.Sprintf(`SELECT p.id, p.title, p.description, p.price, p.category_id, 
	                                   p.seller_id, p.created_at,
	                                   c.id, c.name,
	                                   u.id, u.email
	                          FROM products p
	                          LEFT JOIN categories c ON c.id = p.category_id
	                          LEFT JOIN users u ON u.id = p.seller_id
	                          %s %s
	                          LIMIT $%d OFFSET $%d`, where, order, argIdx, argIdx+1)
	args = append(args, f.Limit, f.Offset)

	rows, err := s.pool.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		var catID *int
		var catName *string
		var sellerID uuid.UUID
		var sellerEmail string
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Description, &p.Price, &p.CategoryID,
			&p.SellerID, &p.CreatedAt,
			&catID, &catName,
			&sellerID, &sellerEmail,
		); err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		if catID != nil && catName != nil {
			p.Category = &model.Category{ID: *catID, Name: *catName}
		}
		p.Seller = &model.UserBrief{ID: sellerID, Email: sellerEmail}
		products = append(products, p)
	}

	return products, total, rows.Err()
}

func (s *ProductStore) ListBySeller(ctx context.Context, sellerID uuid.UUID) ([]model.Product, error) {
	query := `SELECT id, title, description, price, category_id, seller_id, created_at
	          FROM products WHERE seller_id = $1 ORDER BY created_at DESC`
	rows, err := s.pool.Query(ctx, query, sellerID)
	if err != nil {
		return nil, fmt.Errorf("list by seller: %w", err)
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Title, &p.Description, &p.Price, &p.CategoryID, &p.SellerID, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

// --- Images ---

func (s *ProductStore) AddImage(ctx context.Context, img *model.Image) error {
	query := `INSERT INTO product_images (id, product_id, url) VALUES ($1, $2, $3) RETURNING created_at`
	return s.pool.QueryRow(ctx, query, img.ID, img.ProductID, img.URL).Scan(&img.CreatedAt)
}

func (s *ProductStore) GetImages(ctx context.Context, productID uuid.UUID) ([]model.Image, error) {
	query := `SELECT id, product_id, url, created_at FROM product_images WHERE product_id = $1 ORDER BY created_at`
	rows, err := s.pool.Query(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("get images: %w", err)
	}
	defer rows.Close()

	var imgs []model.Image
	for rows.Next() {
		var i model.Image
		if err := rows.Scan(&i.ID, &i.ProductID, &i.URL, &i.CreatedAt); err != nil {
			return nil, err
		}
		imgs = append(imgs, i)
	}
	return imgs, rows.Err()
}

func (s *ProductStore) GetImage(ctx context.Context, id uuid.UUID) (*model.Image, error) {
	img := &model.Image{}
	query := `SELECT id, product_id, url, created_at FROM product_images WHERE id = $1`
	err := s.pool.QueryRow(ctx, query, id).Scan(&img.ID, &img.ProductID, &img.URL, &img.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get image: %w", err)
	}
	return img, nil
}

func (s *ProductStore) DeleteImage(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM product_images WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete image: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}