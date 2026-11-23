package response

import (
	"encoding/json"
	"net/http"
)

type Error struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

func Err(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, Error{Error: http.StatusText(status), Message: msg})
}

func BadRequest(w http.ResponseWriter, msg string)   { Err(w, http.StatusBadRequest, msg) }
func Unauthorized(w http.ResponseWriter, msg string) { Err(w, http.StatusUnauthorized, msg) }
func Forbidden(w http.ResponseWriter, msg string)    { Err(w, http.StatusForbidden, msg) }
func NotFound(w http.ResponseWriter, msg string)     { Err(w, http.StatusNotFound, msg) }
func Conflict(w http.ResponseWriter, msg string)     { Err(w, http.StatusConflict, msg) }
func Internal(w http.ResponseWriter, msg string)     { Err(w, http.StatusInternalServerError, msg) }