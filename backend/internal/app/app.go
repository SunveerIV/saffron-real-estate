package app

import (
	"net/http"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"saffronreal.estate/backend/internal/handler"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/service"
	"saffronreal.estate/backend/internal/util"
)

func New(pool *pgxpool.Pool) (http.Handler, error) {
	userRepository := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepository)

	buyRequests := repository.NewHouseBuyRequestRepository(pool)
	buyRequestService := service.NewHouseBuyRequestService(buyRequests, userService)
	buyRequestHandler := handler.NewHouseBuyRequestHandler(buyRequestService)

	mux := http.NewServeMux()
	rootDirectory, err := util.FindProjectRoot()
	if err != nil {
		return nil, err
	}

	dist := filepath.Join(rootDirectory, "frontend", "dist")
	mux.Handle(
		"GET /assets/",
		http.FileServer(http.Dir(dist)),
	)
	mux.HandleFunc(
		"GET /{$}",
		func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, filepath.Join(dist, "index.html"))
		},
	)

	mux.HandleFunc(
		"GET /api/v1/house-buy-requests",
		buyRequestHandler.GetHouseBuyRequests,
	)
	mux.HandleFunc(
		"POST /api/v1/house-buy-requests",
		buyRequestHandler.NewBuyRequest,
	)

	var root http.Handler = mux

	return root, nil
}
