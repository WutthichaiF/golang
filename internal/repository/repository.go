package repository

import (
	"context"
	"database/sql"
	"project_test/golang/internal/models"
)

type PostgresUsersRepository struct {
	db *sql.DB
}

func NewPostgresUsersRepository(db *sql.DB) *PostgresUsersRepository {
	return &PostgresUsersRepository{db: db}
}

func (r *PostgresUsersRepository) CreateReview(ctx context.Context, rev *models.Review) (int, error) {
	const q = `
      INSERT INTO reviews (user_id, product_id, rating, comment)
      VALUES ($1,$2,$3,$4) RETURNING id`
	var id int
	if err := r.db.QueryRowContext(ctx, q, rev.UserID, rev.ProductID, rev.Rating, rev.Comment).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *PostgresUsersRepository) ListReviewsByProduct(
	ctx context.Context, productID, page, limit int,
) ([]models.Review, int, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM reviews WHERE product_id=$1`, productID,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
        SELECT id, user_id, product_id, rating, comment, created_at
        FROM reviews WHERE product_id=$1
        ORDER BY created_at DESC
        LIMIT $2 OFFSET $3`, productID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []models.Review
	for rows.Next() {
		var rv models.Review
		if err := rows.Scan(&rv.ID, &rv.UserID, &rv.ProductID, &rv.Rating, &rv.Comment, &rv.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, rv)
	}
	return out, total, nil
}
func (r *PostgresUsersRepository) UpdateReview(
	ctx context.Context, reviewID, userID int, rating int, comment string,
) error {
	const q = `
		UPDATE reviews
		   SET rating = $1, comment = $2
		 WHERE id = $3 AND user_id = $4`
	res, err := r.db.ExecContext(ctx, q, rating, comment, reviewID, userID)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *PostgresUsersRepository) DeleteReview(
	ctx context.Context, reviewID, userID int, isAdmin bool,
) error {
	if isAdmin {
		_, err := r.db.ExecContext(ctx, `DELETE FROM reviews WHERE id = $1`, reviewID)
		return err
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM reviews WHERE id = $1 AND user_id = $2`, reviewID, userID)
	return err
}

func (r *PostgresUsersRepository) CreateUser(ctx context.Context, u *models.User) (int, error) {
	const q = `
		INSERT INTO users (first_name, last_name, email, password_hash)
		VALUES ($1,$2,$3,$4)
		RETURNING id`
	var id int
	if err := r.db.QueryRowContext(ctx, q, u.FirstName, u.LastName, u.Email, u.PasswordHash).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *PostgresUsersRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	const q = `
		SELECT id, first_name, last_name, email, password_hash, created_at
		FROM users WHERE email = $1`
	var u models.User
	if err := r.db.QueryRowContext(ctx, q, email).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.PasswordHash, &u.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUsersRepository) ListProducts(ctx context.Context, q models.ListProductsQuery) ([]models.ProductListItem, int, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 12
	}
	offset := (q.Page - 1) * q.Limit

	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM products WHERE $1 = '' OR name ILIKE '%'||$1||'%'`, q.Search,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
  SELECT p.id, p.name, p.price_cents,
         COALESCE(p.image_url, '') AS image_url,      
         COALESCE(AVG(r.rating),0)  AS avg_rating,
         COUNT(r.id)::int           AS total_reviews  
  FROM products p
  LEFT JOIN reviews r ON r.product_id = p.id
  WHERE $1 = '' OR p.name ILIKE '%'||$1||'%'
  GROUP BY p.id
  ORDER BY p.id DESC
  LIMIT $2 OFFSET $3
`, q.Search, q.Limit, offset)

	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []models.ProductListItem
	for rows.Next() {
		var it models.ProductListItem
		if err := rows.Scan(&it.ID, &it.Name, &it.PriceCents, &it.ImageURL, &it.AvgRating, &it.TotalReviews); err != nil {
			return nil, 0, err
		}
		out = append(out, it)
	}
	return out, total, nil
}

func (r *PostgresUsersRepository) GetProductByID(ctx context.Context, id int) (*models.ProductDetail, error) {
	row := r.db.QueryRowContext(ctx, `
  SELECT p.id, p.name, COALESCE(p.description,'') AS description, 
         p.price_cents, COALESCE(p.image_url,'')  AS image_url,    
         COALESCE(AVG(r.rating),0) AS avg_rating,
         COUNT(r.id)::int          AS total_reviews
  FROM products p
  LEFT JOIN reviews r ON r.product_id = p.id
  WHERE p.id = $1
  GROUP BY p.id
`, id)

	var d models.ProductDetail
	if err := row.Scan(&d.ID, &d.Name, &d.Description, &d.PriceCents, &d.ImageURL, &d.AvgRating, &d.TotalReviews); err != nil {
		return nil, err
	}
	return &d, nil
}
