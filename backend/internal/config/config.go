package config

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"saffronreal.estate/backend/internal/util"
)

type Config struct {
	DatabaseURL      string
	Port             string
	MainDatabaseName string
	ResendApiKey     string
	SendEmailAddress string
	FrontendUrl      string
}

func Load() (Config, error) {
	mainDirectory, err := util.FindProjectRoot()
	if err != nil {
		return Config{}, err
	}

	backendDirectory := filepath.Join(mainDirectory, "backend")

	err = godotenv.Load(filepath.Join(backendDirectory, ".env"))
	if err != nil && !os.IsNotExist(err) {
		return Config{}, err
	}
	url := os.Getenv("DATABASE_URL")

	if url == "" {
		return Config{}, errors.New("DATABASE_URL environment variable not set")
	}

	mainDatabaseName := os.Getenv("MAIN_DATABASE_NAME")
	if mainDatabaseName == "" {
		return Config{}, errors.New("MAIN_DATABASE_NAME environment variable not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		return Config{}, errors.New("PORT environment variable not set")
	}

	resendApiKey := os.Getenv("RESEND_API_KEY")
	if resendApiKey == "" {
		return Config{}, errors.New("RESEND_API_KEY environment variable not set")
	}

	sendEmailAddress := os.Getenv("SEND_EMAIL_ADDRESS")
	if sendEmailAddress == "" {
		return Config{}, errors.New("SEND_EMAIL_ADDRESS environment variable not set")
	}

	frontendUrl := os.Getenv("FRONTEND_URL")
	if frontendUrl == "" {
		return Config{}, errors.New("FRONTEND_URL environment variable not set")
	}

	return Config{
		DatabaseURL:      url,
		MainDatabaseName: mainDatabaseName,
		Port:             port,
		ResendApiKey:     resendApiKey,
		SendEmailAddress: sendEmailAddress,
		FrontendUrl:      frontendUrl,
	}, nil
}
