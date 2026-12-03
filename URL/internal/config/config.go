package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURL        string
	Database        string
	DatabaseStats   string
	Collection      string
	CollectionStats string
	JWTSecret       string
	Port            string
}

func InitConfig() (Config, error) {
	err := godotenv.Load("../../.env")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		MongoURL:        os.Getenv("MONGO_URI"),
		Database:        os.Getenv("MONGO_DB_NAME"),
		DatabaseStats:   os.Getenv("MONGO_DB_NAME_STATS"),
		Collection:      os.Getenv("MONGO_COLLECTION_User"),
		CollectionStats: os.Getenv("MONGO_COLLECTION_STATS"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		Port:            os.Getenv("PORT"),
	}
	if cfg.MongoURL == "" || cfg.Database == "" || cfg.Collection == "" || cfg.JWTSecret == "" || cfg.Port == "" {
		return Config{}, errors.New("не заданы переменные окружения")
	}

	return cfg, nil
}
