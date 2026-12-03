package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURL   string
	Database   string
	Collection string
	JWTSecret  string
}

func LoadEnv() (Config, error) {
	err := godotenv.Load("../../.env")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		MongoURL:   os.Getenv("MONGO_URI"),
		Database:   os.Getenv("MONGO_DB_NAME"),
		Collection: os.Getenv("MONGO_COLLECTION_User"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
	}
	if cfg.MongoURL == "" || cfg.Database == "" || cfg.Collection == "" || cfg.JWTSecret == "" {
		return Config{}, errors.New("не заданы переменные окружения")
	}

	return cfg, nil
}
