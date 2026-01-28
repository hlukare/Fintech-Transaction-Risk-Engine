package repository

import (
	"context"
	"fraud-detection-engine/internal/domain"

	"github.com/jmoiron/sqlx"
)

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	query := `INSERT INTO users (id, email, name, phone, role, password_hash, device_info, registration_latitude, registration_longitude, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.Email, user.Name, user.Phone, user.Role, user.PasswordHash, user.DeviceInfo, user.RegistrationLatitude, user.RegistrationLongitude, user.CreatedAt)
	return err
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	user := &domain.User{}
	query := `SELECT id, email, name, phone, role, password_hash, device_info, registration_latitude, registration_longitude, created_at FROM users WHERE id = $1`
	err := r.db.GetContext(ctx, user, query, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	user := &domain.User{}
	query := `SELECT id, email, name, phone, role, password_hash, device_info, registration_latitude, registration_longitude, created_at FROM users WHERE email = $1`
	err := r.db.GetContext(ctx, user, query, email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
	var users []*domain.User
	query := `SELECT id, email, name, phone, role, password_hash, device_info, registration_latitude, registration_longitude, created_at FROM users ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &users, query)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	query := `UPDATE users SET email=$1, name=$2, phone=$3, role=$4, device_info=$5, registration_latitude=$6, registration_longitude=$7 WHERE id=$8`
	_, err := r.db.ExecContext(ctx, query, user.Email, user.Name, user.Phone, user.Role, user.DeviceInfo, user.RegistrationLatitude, user.RegistrationLongitude, user.ID)
	return err
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
