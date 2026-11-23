package handler

import (
	"net/http"

	"marketplace/internal/pkg/response"
	"marketplace/internal/service"
)

type UserHandler struct {
	users *service.UserService
}

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		response.Unauthorized(w, "not authenticated")
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		response.Internal(w, "failed to get user")
		return
	}
	response.JSON(w, http.StatusOK, user)
}