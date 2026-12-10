package repository

import (
	"context"
	"errors"
	"fmt"

	"sispentri/backend/models/entity"
	variabel "sispentri/backend/models/var"
	repoHelper "sispentri/backend/repository/helper"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreatePatient(ctx context.Context, data entity.Patient) error
	DeletePatient(ctx context.Context, idPatient int) error
	UpdatePatient(ctx context.Context, idPatient int, data entity.Patient) error
}

type userRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreatePatient(ctx context.Context, data entity.Patient) error {
	if err := r.db.WithContext(ctx).Create(data).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return repoHelper.ValidateErrRepo(err, pgErr)
		}
		return fmt.Errorf("500 - gagal menyimpan data pasien: %w", err)
	}
	return nil
}

func (r *userRepository) DeletePatient(ctx context.Context, idPatient int) error {
	result := r.db.Model(&entity.Patient{}).Where("id = ?", idPatient).Update("is_active", 0)
	if result.Error != nil {
		var pgErr *pgconn.PgError
		if errors.As(result.Error, &pgErr) {
			return repoHelper.ValidateErrRepo(result.Error, pgErr)
		}
		return fmt.Errorf("500 - gagal menghapus data pasien: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return variabel.ErrPatientNotFound
	}
	return nil
}

func (r *userRepository) UpdatePatient(ctx context.Context, idPatient int, data entity.Patient) error {
	result := r.db.Model(&entity.Patient{}).
		Where("id = ?", idPatient).
		Updates(entity.Patient{
			Name:      data.Name,
			Age:       data.Age,
			Gender:    data.Gender,
			Device_id: data.Device_id,
		})
	if result.Error != nil {
		var pgErr *pgconn.PgError
		if errors.As(result.Error, &pgErr) {
			return repoHelper.ValidateErrRepo(result.Error, pgErr)
		}
		return fmt.Errorf("500 - gagal mengupdate data pasien: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return variabel.ErrPatientNotFound
	}
	return nil
}
