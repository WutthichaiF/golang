package service

import (
	"context"
	"fmt"
	"project_test/golang/internal/models"
	"project_test/golang/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	UserRepo repository.InterfaceRepository
}

func NewUsersService(userRepo repository.InterfaceRepository) *UserService {
	return &UserService{UserRepo: userRepo}
}

func (s *UserService) CreateReview(ctx context.Context, rev *models.Review) (int, error) {
	if rev.Rating < 1 || rev.Rating > 5 {
		return 0, fmt.Errorf("invalid rating")
	}
	return s.UserRepo.CreateReview(ctx, rev)
}

func (s *UserService) ListReviewsByProduct(ctx context.Context, productID, page, limit int) ([]models.Review, int, error) {
	return s.UserRepo.ListReviewsByProduct(ctx, productID, page, limit)
}

func (s *UserService) UpdateReview(ctx context.Context, reviewID, userID int, rating int, comment string) error {
	return s.UserRepo.UpdateReview(ctx, reviewID, userID, rating, comment)
}

func (s *UserService) DeleteReview(ctx context.Context, reviewID, userID int, isAdmin bool) error {
	return s.UserRepo.DeleteReview(ctx, reviewID, userID, isAdmin)
}

func (s *UserService) Register(ctx context.Context, u *models.User, plain string) (int, error) {
	if len(plain) < 8 {
		return 0, fmt.Errorf("password too short")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), 12)
	if err != nil {
		return 0, err
	}
	u.PasswordHash = string(hash)
	return s.UserRepo.CreateUser(ctx, u)
}

func (s *UserService) Login(ctx context.Context, email, plain string) (*models.User, error) {
	u, err := s.UserRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(plain)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	return u, nil
}

func (s *UserService) ListProducts(ctx context.Context, q models.ListProductsQuery) ([]models.ProductListItem, int, error) {
	return s.UserRepo.ListProducts(ctx, q)
}

func (s *UserService) GetProductByID(ctx context.Context, id int) (*models.ProductDetail, error) {
	return s.UserRepo.GetProductByID(ctx, id)
}
