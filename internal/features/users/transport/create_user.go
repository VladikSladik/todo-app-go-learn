package user_transport_http

import (
	"encoding/json"
	"fmt"
	"net/http"

	core_logger "github.com/VladikSladik/todo-app-go-learn/internal/core/logger"
)

type CreateUserRequest struct {
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

type CreateUserResponse struct {
	Id          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {

	logger := core_logger.FromContext(r.Context())

	logger.Debug("Create user handler start")

	if err := json.NewDecoder(r.Body).Decode(&r); err != nil {
		fmt.Errorf("create user decode error: %w", err)
	}

	rw.WriteHeader(http.StatusOK)

}
