package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Product struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Price       float64    `json:"price"`
	CategoryID  *int       `json:"category_id,omitempty"`
	Category    *Category  `json:"category,omitempty"`
	SellerID    uuid.UUID  `json:"seller_id"`
	Seller      *UserBrief `json:"seller,omitempty"`
	Images      []Image    `json:"images,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type UserBrief struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
}

type Image struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

// --- DTOs ---

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

type CreateProductRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	CategoryID  *int    `json:"category_id"`
}

type UpdateProductRequest struct {
	Title       *string  `json:"title"`
	Description *string  `json:"description"`
	Price       *float64 `json:"price"`
	CategoryID  *int     `json:"category_id"`
}

type ProductFilter struct {
	Search     string
	CategoryID *int
	MinPrice   *float64
	MaxPrice   *float64
	SortBy     string // "price_asc", "price_desc", "date_desc", "date_asc"
	Limit      int
	Offset     int
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int         `json:"total"`
	Limit      int         `json:"limit"`
	Offset     int         `json:"offset"`
	HasMore    bool        `json:"has_more"`
}