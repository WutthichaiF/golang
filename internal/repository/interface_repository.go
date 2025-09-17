package repository

import (
	"context"
	"project_test/golang/internal/models"
)

type InterfaceRepository interface {
	// Users
	CreateUser(ctx context.Context, u *models.User) (int, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)

	// Products
	ListProducts(ctx context.Context, q models.ListProductsQuery) ([]models.ProductListItem, int, error)
	GetProductByID(ctx context.Context, id int) (*models.ProductDetail, error)

	// Reviews
	CreateReview(ctx context.Context, r *models.Review) (int, error)
	ListReviewsByProduct(ctx context.Context, productID, page, limit int) ([]models.Review, int, error)
	UpdateReview(ctx context.Context, reviewID, userID int, rating int, comment string) error
	DeleteReview(ctx context.Context, reviewID, userID int, isAdmin bool) error
}
