package server

import (
	"log"
	"net/http"
	"oolio-assignment/handlers"
	"oolio-assignment/repository"
	"oolio-assignment/services"
)

type Server struct {
	repo          repository.Repo
	couponService services.CouponService
}

func NewServer(repo repository.Repo, couponService services.CouponService) *Server {
	return &Server{
		repo:          repo,
		couponService: couponService,
	}
}

func (s *Server) Start(port string) {
	productHandler := handlers.NewProductHandler(s.repo)
	orderHandler := handlers.NewOrderHandler(s.repo, s.couponService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /product", productHandler.ListProducts)
	mux.HandleFunc("GET /product/{id}", productHandler.GetProduct)
	mux.HandleFunc("POST /order", orderHandler.PlaceOrder)

	fileServer := http.FileServer(http.Dir("./public"))
	mux.Handle("/", fileServer)

	log.Println("Server starting on :", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
