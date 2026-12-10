package repository

import (
	"context"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sispentri/backend/models/entity"
)

func TestCreatePatientErrorBukanPgError(t *testing.T) {
	dsn := "host=127.0.0.1 user=test password=test dbname=test port=1 sslmode=disable connect_timeout=1"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("gagal bikin koneksi: %v", err)
	}

	repo := NewRepository(db)

	err = repo.CreatePatient(context.Background(), entity.Patient{
		Name:      "Budi Santoso",
		Gender:    "Laki-laki",
		Device_id: 1,
	})

	if err == nil {
		t.Fatalf("mau error koneksi, tapi nil")
	}

	if !strings.HasPrefix(err.Error(), "500 - gagal menyimpan data pasien:") {
		t.Errorf("error = %q, mau dibungkus dengan prefix 500", err.Error())
	}
}

func TestDeletePatientErrorBukanPgError(t *testing.T) {
	dsn := "host=127.0.0.1 user=test password=test dbname=test port=1 sslmode=disable connect_timeout=1"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("gagal bikin koneksi: %v", err)
	}

	repo := NewRepository(db)

	err = repo.DeletePatient(context.Background(), 5)

	if err == nil {
		t.Fatalf("mau error koneksi, tapi nil")
	}

	if !strings.HasPrefix(err.Error(), "500 - gagal menghapus data pasien:") {
		t.Errorf("error = %q, mau dibungkus dengan prefix 500", err.Error())
	}
}

func TestUpdatePatientErrorBukanPgError(t *testing.T) {
	dsn := "host=127.0.0.1 user=test password=*** dbname=test port=1 sslmode=disable connect_timeout=1"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("gagal bikin koneksi: %v", err)
	}

	repo := NewRepository(db)

	err = repo.UpdatePatient(context.Background(), 5, entity.Patient{
		Name:      "Budi Santoso",
		Age:       30,
		Gender:    "Laki-laki",
		Device_id: 1,
	})

	if err == nil {
		t.Fatalf("mau error koneksi, tapi nil")
	}

	if !strings.HasPrefix(err.Error(), "500 - gagal mengupdate data pasien:") {
		t.Errorf("error = %q, mau dibungkus dengan prefix 500", err.Error())
	}
}
