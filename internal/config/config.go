package config

import "os"

type Config struct {
	Port string
}

func Load() (*Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("APP_PORT")
	}
	if port == "" {
		port = "8080"
	}

	return &Config{
		Port: port,
	}, nil
}
