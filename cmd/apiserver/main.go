package main

import (
	"context"
	"log"
	"time"

	"github.com/AbramovArseniy/ShopOrders/internal/app/apiserver"
	"github.com/AbramovArseniy/ShopOrders/internal/app/config"

	"github.com/jackc/pgx/v5"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx, _ := context.WithTimeout(context.Background(), 120*time.Second)

	db, err := pgx.Connect(ctx, cfg.DBAddr)
	if err != nil {
		log.Fatal("can't open database", err.Error())
	}

	server := apiserver.NewServer(cfg.ServerAddr, db)
	log.Println("Server Started")
	err = server.Start()
	if err != nil {
		log.Fatal(err)
	}
}
