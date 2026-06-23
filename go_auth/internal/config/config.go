package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI   string
	MongoDB    string
	ServerPort string
	JWTSecret  string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		MongoURI:   strings.TrimSpace(os.Getenv("MONGO_URI")),
		MongoDB:    strings.TrimSpace(os.Getenv("MONGO_DB_NAME")),
		ServerPort: strings.TrimSpace(os.Getenv("PORT")),
		JWTSecret:  strings.TrimSpace(os.Getenv("JWT_SECRET")),
	}

	if cfg.MongoURI == "" ||
		cfg.MongoDB == "" ||
		cfg.ServerPort == "" ||
		cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("one or more environment variables are not set")
	}

	fmt.Printf("Loaded Config: %+v\n", cfg)

	return cfg, nil

	// if err := godotenv.Load(); err != nil {
	// 	return Config{}, fmt.Errorf("Failed to load .env")
	// }

	// MongoURI, err := extractEnv("MONGO_URI")
	// if err != nil {
	// 	return Config{}, err

	// }

	// MongoDB, err := extractEnv("MONGO_DB_NAME")
	// if err != nil {
	// 	return Config{}, err
	// }

	// ServerPort, err := extractEnv("PORT")
	// if err != nil {
	// 	return Config{}, err
	// }

	// JWTSecret, err := extractEnv("JWT_SECRET")
	// if err != nil {
	// 	return Config{}, err
	// }

	// return Config{
	// 	MongoURI:   MongoURI,
	// 	MongoDB:    MongoDB,
	// 	ServerPort: ServerPort,
	// 	JWTSecret:  JWTSecret,
	// }, nil

}

func extractEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("environment variable %s is not set", key)
	}
	return value, nil
}
