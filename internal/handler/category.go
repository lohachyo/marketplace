package handler

import (
	"net/http"

	"marketplace/internal/pkg/response"
	"marketplace/internal/store"
)

type CategoryHandler struct {
	categories *store.CategoryStore
}

func NewCategoryHandler(categories *store.CategoryStore) *CategoryHandler {
	return &CategoryHandler{categories: categories}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	cats, err := h.categories.List(r.Context())
	if err != nil {
		response.Internal(w, "failed to list categories")
		return
	}
	response.JSON(w, http.StatusOK, cats)
}