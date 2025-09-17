package server

import (
	"project_test/golang/internal/handler"

	"github.com/gorilla/mux"
)

func NewRouter(h *handler.UsersHandler) *mux.Router {
	r := mux.NewRouter()
	// Auth
	r.HandleFunc("/auth/register", h.Register).Methods("POST")
	r.HandleFunc("/auth/login", h.Login).Methods("POST")

	// Products (public)
	r.HandleFunc("/products", h.ListProducts).Methods("GET")
	r.HandleFunc("/products/{id}", h.GetProductByID).Methods("GET")

	// Reviews
	r.HandleFunc("/products/{id}/reviews", h.ListReviewsByProduct).Methods("GET")
	r.HandleFunc("/products/{id}/reviews", h.CreateReview).Methods("POST")
	r.HandleFunc("/reviews/{id}", h.UpdateReview).Methods("PUT")
	r.HandleFunc("/reviews/{id}", h.DeleteReview).Methods("DELETE")
	return r
}
