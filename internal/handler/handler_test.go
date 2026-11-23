package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"marketplace/internal/config"
	"marketplace/internal/handler"
	"marketplace/internal/pkg/jwtutil"
	"marketplace/internal/service"
	"marketplace/internal/storage"
	"marketplace/internal/store"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Integration test helpers — require real PostgreSQL and MinIO.
// Run with: go test -tags=integration ./...

func setupTest(t *testing.T) (http.Handler, *pgxpool.Pool, func()) {
	t.Helper()
	cfg := config.Load()
	ctx := context.Background()

	pool, err := store.NewPool(ctx, cfg.Database.DSN())
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}

	// Clean tables
	_, _ = pool.Exec(ctx, `TRUNCATE product_images, products, users RESTART IDENTITY CASCADE`)

	minioStore, err := storage.NewMinIO(
		cfg.MinIO.Endpoint, cfg.MinIO.AccessKey, cfg.MinIO.SecretKey,
		cfg.MinIO.Bucket+"-test", cfg.MinIO.PublicURL, cfg.MinIO.UseSSL,
	)
	if err != nil {
		t.Skipf("minio not available: %v", err)
	}

	userStore := store.NewUserStore(pool)
	productStore := store.NewProductStore(pool)
	categoryStore := store.NewCategoryStore(pool)

	jwtMgr := jwtutil.NewManager("test-secret", "test-secret-r", 0, 0)
	authSvc := service.NewAuthService(userStore, jwtMgr)
	userSvc := service.NewUserService(userStore)
	productSvc := service.NewProductService(productStore)

	router := handler.NewRouter(jwtMgr, authSvc, userSvc, productSvc, categoryStore, minioStore)
	return router, pool, func() { pool.Close() }
}

func registerUser(t *testing.T, router http.Handler, email, password string) string {
	t.Helper()
	body := fmt.Sprintf(`{"email":"%s","password":"%s"}`, email, password)
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(w.Body).Decode(&resp)
	return resp.AccessToken
}

func TestRegisterAndLogin(t *testing.T) {
	router, _, cleanup := setupTest(t)
	defer cleanup()

	// Register
	body := `{"email":"test@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Duplicate registration
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body)))
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w.Code)
	}

	// Login
	body = `{"email":"test@example.com","password":"password123"}`
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Wrong password
	body = `{"email":"test@example.com","password":"wrong"}`
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(body)))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestCreateProductRequiresAuth(t *testing.T) {
	router, _, cleanup := setupTest(t)
	defer cleanup()

	body := `{"title":"Test","description":"Desc","price":10}`
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/products", bytes.NewBufferString(body)))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestCannotEditOthersProduct(t *testing.T) {
	router, _, cleanup := setupTest(t)
	defer cleanup()

	token1 := registerUser(t, router, "user1@example.com", "password123")
	token2 := registerUser(t, router, "user2@example.com", "password123")

	// User1 creates product
	body := `{"title":"User1 Product","description":"Desc","price":100}`
	req := httptest.NewRequest("POST", "/api/products", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+token1)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", w.Code, w.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	json.NewDecoder(w.Body).Decode(&created)

	// User2 tries to edit
	body = `{"title":"Hacked"}`
	req = httptest.NewRequest("PUT", "/api/products/"+created.ID, bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+token2)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

func TestProductValidation(t *testing.T) {
	router, _, cleanup := setupTest(t)
	defer cleanup()

	token := registerUser(t, router, "val@example.com", "password123")

	cases := []struct {
		body   string
		expect int
	}{
		{`{"title":"","price":10}`, http.StatusBadRequest},
		{`{"title":"OK","price":-1}`, http.StatusBadRequest},
		{`{"title":"OK","price":10}`, http.StatusCreated},
	}
	for _, c := range cases {
		req := httptest.NewRequest("POST", "/api/products", bytes.NewBufferString(c.body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != c.expect {
			t.Errorf("body=%s: expected %d, got %d: %s", c.body, c.expect, w.Code, w.Body.String())
		}
	}
}

func TestSearchAndFilter(t *testing.T) {
	router, _, cleanup := setupTest(t)
	defer cleanup()

	token := registerUser(t, router, "search@example.com", "password123")

	// Create products
	products := []string{
		`{"title":"iPhone 15","description":"Phone","price":999,"category_id":1}`,
		`{"title":"Samsung Galaxy","description":"Phone","price":799,"category_id":1}`,
		`{"title":"MacBook Pro","description":"Laptop","price":1999,"category_id":1}`,
		`{"title":"T-Shirt","description":"Clothes","price":20,"category_id":2}`,
	}
	for _, p := range products {
		req := httptest.NewRequest("POST", "/api/products", bytes.NewBufferString(p))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("create failed: %d %s", w.Code, w.Body.String())
		}
	}

	// Search by name
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/products?search=iphone", nil))
	var resp struct {
		Data  []map[string]interface{} `json:"data"`
		Total int                      `json:"total"`
	}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Total != 1 {
		t.Errorf("search 'iphone': expected 1, got %d", resp.Total)
	}

	// Filter by category
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/products?category_id=2", nil))
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Total != 1 {
		t.Errorf("category 2: expected 1, got %d", resp.Total)
	}

	// Filter by price range
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/products?min_price=500&max_price=1500", nil))
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Total != 2 {
		t.Errorf("price 500-1500: expected 2, got %d", resp.Total)
	}

	// Pagination
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/products?limit=2&offset=0", nil))
	json.NewDecoder(w.Body).Decode(&resp)
	if len(resp.Data) != 2 {
		t.Errorf("pagination: expected 2 items, got %d", len(resp.Data))
	}
}