package main

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/AbramovArseniy/ShopOrders/db/postgres"
	"github.com/caarlos0/env/v6"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	"github.com/rs/zerolog"
)

func main() {
	if err := migrate(); err != nil {
		log.Println("Err:", err.Error())
		os.Exit(1)
	}
}

type Config struct {
	DbAddress string `env:"ORDERS_DB_ADDR,required"`
	LogLevel  string `env:"LOG_LVL" envDefault:"info"`
}

func migrate() error {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	migrator, err := NewMigrator(cfg.DbAddress, postgres.Migrations())
	if err != nil {
		return fmt.Errorf("failed to create migrator: %w", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	defer func() {
		if err := migrator.Close(); err != nil {
			log.Println("failed to close migrator:", err.Error())
		}
	}()

	results, err := migrator.Up(ctx)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	arr := zerolog.Arr()
	for _, result := range results {
		arr.Str(result.String())
	}
	log.Println("migrations run successfully")

	return nil
}

func NewMigrator(connString string, dir fs.FS, opts ...goose.ProviderOption) (*goose.Provider, error) {
	config, err := pgx.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("pg cfg: %w", err)
	}

	conn := sql.OpenDB(stdlib.GetConnector(*config))

	return goose.NewProvider(database.DialectPostgres, conn, dir, opts...)
}
