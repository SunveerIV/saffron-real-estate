package app

import (
	"net/http"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/resend/resend-go/v4"
	"saffronreal.estate/backend/internal/config"
	"saffronreal.estate/backend/internal/handler"
	"saffronreal.estate/backend/internal/repository"
	"saffronreal.estate/backend/internal/service"
	"saffronreal.estate/backend/internal/util"
)

func New(pool *pgxpool.Pool, cfg config.Config) (http.Handler, error) {
	userRepository := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepository)

	magicLinkTokens := repository.NewMagicLinkTokenRepository(pool)
	magicLinkTokenService := service.NewMagicLinkTokenService(magicLinkTokens, userService)

	buyRequests := repository.NewHouseBuyRequestRepository(pool)
	buyRequestService := service.NewHouseBuyRequestService(buyRequests, userService)
	buyRequestHandler := handler.NewHouseBuyRequestHandler(buyRequestService)

	sendEmailService := service.NewEmailService(
		resend.NewClient(cfg.ResendApiKey),
		cfg.SendEmailAddress,
		magicLinkTokenService,
		cfg.FrontendUrl,
	)
	sendEmailHandler := handler.NewSendEmailHandler(sendEmailService)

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

	mux.HandleFunc(
		"POST /api/v1/auth/magic-link",
		sendEmailHandler.GetMagicLink,
	)

	var root http.Handler = mux

	return root, nil
}
