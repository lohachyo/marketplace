package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"marketplace/internal/pkg/jwtutil"
	"marketplace/internal/service"
	"marketplace/internal/storage"
	"marketplace/internal/store"
)

func NewRouter(
	jwtMgr *jwtutil.Manager,
	authSvc *service.AuthService,
	userSvc *service.UserService,
	productSvc *service.ProductService,
	catStore *store.CategoryStore,
	minioStore *storage.MinIO,
) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	authH := NewAuthHandler(authSvc)
	userH := NewUserHandler(userSvc)
	productH := NewProductHandler(productSvc)
	imageH := NewImageHandler(productSvc, minioStore)
	catH := NewCategoryHandler(catStore)

	r.Route("/api", func(r chi.Router) {
		// Public
		r.Post("/auth/register", authH.Register)
		r.Post("/auth/login", authH.Login)
		r.Post("/auth/refresh", authH.Refresh)
		r.Get("/categories", catH.List)
		r.Get("/products", productH.List)
		r.Get("/products/{id}", productH.Get)

		// Protected
		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(jwtMgr))
			r.Get("/auth/me", userH.Me)
			r.Post("/products", productH.Create)
			r.Put("/products/{id}", productH.Update)
			r.Delete("/products/{id}", productH.Delete)
			r.Get("/products/me", productH.MyProducts)
			r.Post("/products/{id}/images", imageH.Upload)
			r.Delete("/products/{id}/images/{imageId}", imageH.Delete)
		})
	})

	return r
}