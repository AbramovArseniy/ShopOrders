package config

import (
	"log"

	"github.com/caarlos0/env/v6"
	"github.com/joho/godotenv"
)

type AppConfig struct {
	ServerAddr string `env:"ORDERS_SERVER_ADDR,required"`
	DBAddr     string `env:"ORDERS_DB_ADDR,required"`
}

func NewConfig() (AppConfig, error) {
	cfg := AppConfig{}

	if err := godotenv.Load(); err == nil {
		log.Println("Loaded .env file")
	}

	if err := env.Parse(&cfg); err != nil {
		return AppConfig{}, err
	}

	return cfg, nil
}
