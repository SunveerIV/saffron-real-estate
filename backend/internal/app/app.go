package app

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"saffronreal.estate/backend/internal/handler"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/service"
)

func New(pool *pgxpool.Pool) http.Handler {
	userRepository := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	buyRequests := repository.NewHouseBuyRequestRepository(pool)
	buyRequestService := service.NewHouseBuyRequestService(buyRequests, userService)
	buyRequestHandler := handler.NewHouseBuyRequestHandler(buyRequestService)

	mux := http.NewServeMux()

	mux.HandleFunc(
		"POST /api/v1/users",
		userHandler.Create,
	)

	mux.HandleFunc(
		"GET /api/v1/users/{id}",
		userHandler.GetByEmail,
	)

	mux.HandleFunc(
		"POST /api/v1/house-buy-requests",
		buyRequestHandler.NewBuyRequest,
	)

	var root http.Handler = mux

	return root
}
