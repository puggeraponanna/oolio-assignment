package main

import (
	"database/sql"
	"log"
	"os"

	"oolio-assignment/config"
	"oolio-assignment/repository"
	"oolio-assignment/server"
	"oolio-assignment/services"

	"github.com/dgraph-io/badger/v4"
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

	if err := os.MkdirAll(cfg.Coupons.BadgerDir, 0755); err != nil {
		log.Fatal("Could not create badger directory:", err)
	}
	badgerDB, err := badger.Open(badger.DefaultOptions(cfg.Coupons.BadgerDir).WithLogger(nil))
	if err != nil {
		log.Fatal("Could not open badger database:", err)
	}
	defer badgerDB.Close()

	repo := repository.NewPostgresRepo(db)
	couponService := services.NewCouponService(cfg.Coupons.Dir, badgerDB)

	go couponService.StartBackgroundIngestion()

	server := server.NewServer(repo, couponService)

	server.Start(cfg.Server.Port)
}
