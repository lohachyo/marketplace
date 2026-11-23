package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"marketplace/internal/pkg/response"
	"marketplace/internal/service"
	"marketplace/internal/storage"
	"marketplace/internal/store"
)

type ImageHandler struct {
	products *service.ProductService
	minio    *storage.MinIO
}

func NewImageHandler(products *service.ProductService, minio *storage.MinIO) *ImageHandler {
	return &ImageHandler{products: products, minio: minio}
}

func (h *ImageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		response.Unauthorized(w, "not authenticated")
		return
	}
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.BadRequest(w, "invalid product id")
		return
	}

	if err := r.ParseMultipartForm(15 << 20); err != nil {
		response.BadRequest(w, "failed to parse multipart form")
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		response.BadRequest(w, "image field is required")
		return
	}
	defer file.Close()

	url, err := h.minio.Upload(r.Context(), file, header)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	img, err := h.products.AddImage(r.Context(), userID, productID, url)
	if err != nil {
		// Rollback: delete from MinIO
		_ = h.minio.Delete(r.Context(), url)
		if errors.Is(err, store.ErrProductNotFound) {
			response.NotFound(w, "product not found")
			return
		}
		if errors.Is(err, store.ErrForbidden) {
			response.Forbidden(w, "you can only add images to your own products")
			return
		}
		response.Internal(w, "failed to save image")
		return
	}
	response.JSON(w, http.StatusCreated, img)
}

func (h *ImageHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		response.Unauthorized(w, "not authenticated")
		return
	}
	imageID, err := uuid.Parse(chi.URLParam(r, "imageId"))
	if err != nil {
		response.BadRequest(w, "invalid image id")
		return
	}

	if err := h.products.DeleteImage(r.Context(), userID, imageID); err != nil {
		if errors.Is(err, store.ErrProductNotFound) {
			response.NotFound(w, "image not found")
			return
		}
		if errors.Is(err, store.ErrForbidden) {
			response.Forbidden(w, "you can only delete images from your own products")
			return
		}
		response.Internal(w, "failed to delete image")
		return
	}
	response.JSON(w, http.StatusNoContent, nil)
}