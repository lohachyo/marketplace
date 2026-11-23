package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"marketplace/internal/model"
	"marketplace/internal/pkg/response"
	"marketplace/internal/service"
	"marketplace/internal/store"
)

type ProductHandler struct {
	products *service.ProductService
}

func NewProductHandler(products *service.ProductService) *ProductHandler {
	return &ProductHandler{products: products}
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := model.ProductFilter{
		Search: q.Get("search"),
		SortBy: q.Get("sort"),
	}
	if v := q.Get("category_id"); v != "" {
		if id, err := strconv.Atoi(v); err == nil {
			f.CategoryID = &id
		}
	}
	if v := q.Get("min_price"); v != "" {
		if p, err := strconv.ParseFloat(v, 64); err == nil {
			f.MinPrice = &p
		}
	}
	if v := q.Get("max_price"); v != "" {
		if p, err := strconv.ParseFloat(v, 64); err == nil {
			f.MaxPrice = &p
		}
	}
	if v := q.Get("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil {
			f.Limit = l
		}
	}
	if v := q.Get("offset"); v != "" {
		if o, err := strconv.Atoi(v); err == nil {
			f.Offset = o
		}
	}

	resp, err := h.products.List(r.Context(), f)
	if err != nil {
		response.Internal(w, "failed to list products")
		return
	}
	response.JSON(w, http.StatusOK, resp)
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.BadRequest(w, "invalid product id")
		return
	}
	p, err := h.products.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrProductNotFound) {
			response.NotFound(w, "product not found")
			return
		}
		response.Internal(w, "failed to get product")
		return
	}
	response.JSON(w, http.StatusOK, p)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		response.Unauthorized(w, "not authenticated")
		return
	}
	var req model.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid json")
		return
	}
	p, err := h.products.Create(r.Context(), userID, req)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, p)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		response.Unauthorized(w, "not authenticated")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.BadRequest(w, "invalid product id")
		return
	}
	var req model.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid json")
		return
	}
	p, err := h.products.Update(r.Context(), userID, id, req)
	if err != nil {
		if errors.Is(err, store.ErrProductNotFound) {
			response.NotFound(w, "product not found")
			return
		}
		if errors.Is(err, store.ErrForbidden) {
			response.Forbidden(w, "you can only edit your own products")
			return
		}
		response.BadRequest(w, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, p)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		response.Unauthorized(w, "not authenticated")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.BadRequest(w, "invalid product id")
		return
	}
	if err := h.products.Delete(r.Context(), userID, id); err != nil {
		if errors.Is(err, store.ErrProductNotFound) {
			response.NotFound(w, "product not found")
			return
		}
		if errors.Is(err, store.ErrForbidden) {
			response.Forbidden(w, "you can only delete your own products")
			return
		}
		response.Internal(w, "failed to delete product")
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}

func (h *ProductHandler) MyProducts(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		response.Unauthorized(w, "not authenticated")
		return
	}
	products, err := h.products.ListBySeller(r.Context(), userID)
	if err != nil {
		response.Internal(w, "failed to list products")
		return
	}
	response.JSON(w, http.StatusOK, products)
}