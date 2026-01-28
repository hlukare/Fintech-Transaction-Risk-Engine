package repository

import (
	"context"
	"fraud-detection-engine/internal/domain"
	"github.com/jmoiron/sqlx"
)

type deviceFingerprintRepository struct {
	db *sqlx.DB
}

func NewDeviceFingerprintRepository(db *sqlx.DB) domain.DeviceFingerprintRepository {
	return &deviceFingerprintRepository{db: db}
}

func (r *deviceFingerprintRepository) Create(ctx context.Context, device *domain.DeviceFingerprint) error {
	query := `INSERT INTO device_fingerprints 
	(id, user_id, fingerprint_hash, last_seen_at, created_at)
	VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query,
		device.ID, device.UserID, device.FingerprintHash, device.LastSeenAt, device.CreatedAt)
	return err
}

func (r *deviceFingerprintRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.DeviceFingerprint, error) {
	var devices []*domain.DeviceFingerprint
	query := `SELECT id, user_id, fingerprint_hash, last_seen_at, created_at 
	FROM device_fingerprints WHERE user_id = $1 ORDER BY last_seen_at DESC`
	err := r.db.SelectContext(ctx, &devices, query, userID)
	if err != nil {
		return nil, err
	}
	return devices, nil
}

func (r *deviceFingerprintRepository) GetByFingerprintHash(ctx context.Context, hash string) (*domain.DeviceFingerprint, error) {
	device := &domain.DeviceFingerprint{}
	query := `SELECT id, user_id, fingerprint_hash, last_seen_at, created_at 
	FROM device_fingerprints WHERE fingerprint_hash = $1`
	err := r.db.GetContext(ctx, device, query, hash)
	if err != nil {
		return nil, err
	}
	return device, nil
}

func (r *deviceFingerprintRepository) UpdateLastUsed(ctx context.Context, id string) error {
	query := `UPDATE device_fingerprints SET last_seen_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *deviceFingerprintRepository) MarkAsKnown(ctx context.Context, id string) error {
	// No is_new field in strict schema - this is a no-op
	return nil
}
