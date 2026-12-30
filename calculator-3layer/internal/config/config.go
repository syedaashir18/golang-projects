package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        string
}

// Load .env file aur environment se settings parhta hai
func Load() (Config, error) {
	// .env na ho to koi masla nahi, environment variables use honge
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}
	c := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		Port:        os.Getenv("PORT"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL set karein")
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET kam az kam 32 characters ka ho")
	}
	if c.Port == "" {
		c.Port = "8080"
	}
	return c, nil
}
