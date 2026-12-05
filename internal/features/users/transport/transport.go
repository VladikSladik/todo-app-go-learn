package user_transport_http

import (
	"net/http"

	core_http_server "github.com/VladikSladik/todo-app-go-learn/internal/core/transport/http/server"
)

type UsersHTTPHandler struct {
	userService UserService
}

type UserService interface {
}

func NewUsersHTTPHandlers(userService UserService) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		userService: userService,
	}
}

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Path:    "/users",
			Method:  http.MethodPost,
			Handler: h.CreateUser,
		},
	}
}
