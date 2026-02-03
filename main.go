package main

import (
	"database/sql"
	"log"

	"oolio-assignment/config"
	"oolio-assignment/repository"
	"oolio-assignment/server"
	"oolio-assignment/services"

	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.LoadFromFile("config.json")
	if err != nil {
		log.Fatal("Could not load config from config.json", err)
	}

	connStr := config.GetConnectionString(cfg)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Cannot connect to database:", err)
	}

	repo := repository.NewPostgresRepo(db)
	couponService := services.NewCouponService(repo)

	err = couponService.IngestCoupons(cfg.Coupons.Dir)
	if err != nil {
		log.Fatal("Could not ingest coupons", err)
	}

	server := server.NewServer(repo, couponService)

	server.Start(cfg.Server.Port)
}
