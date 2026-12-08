package service

import (
	"context"
	"errors"
	"testing"

	"sispentri/backend/models/dto"
	"sispentri/backend/models/entity"
	variabel "sispentri/backend/models/var"
)

type fakeRepo struct {
	err       error
	called    bool
	received  entity.Patient
	deletedID int
}

func (f *fakeRepo) CreatePatient(ctx context.Context, data entity.Patient) error {
	f.called = true
	f.received = data
	return f.err
}

func (f *fakeRepo) DeletePatient(ctx context.Context, idPatient int) error {
	f.called = true
	f.deletedID = idPatient
	return f.err
}

func TestCreatePatient(t *testing.T) {
	tests := []struct {
		name       string
		request    dto.PatientRequest
		repoErr    error
		wantErr    string
		wantCalled bool
	}{
		{
			name:       "data valid diteruskan ke repo",
			request:    dto.PatientRequest{Name: "Budi Santoso", Gender: "Laki-laki", Device_id: 1},
			wantCalled: true,
		},
		{
			name:       "nama kurang dari 3 ditolak sebelum repo",
			request:    dto.PatientRequest{Name: "Bu", Gender: "Laki-laki", Device_id: 1},
			wantErr:    "panjang nama minimal 3",
			wantCalled: false,
		},
		{
			name:       "gender salah ditolak sebelum repo",
			request:    dto.PatientRequest{Name: "Budi Santoso", Gender: "L", Device_id: 1},
			wantErr:    "Gender tidak ditemukan",
			wantCalled: false,
		},
		{
			name:       "error repo diteruskan apa adanya",
			request:    dto.PatientRequest{Name: "Budi Santoso", Gender: "Perempuan", Device_id: 9},
			repoErr:    errors.New("perangkat tidak ditemukan"),
			wantErr:    "perangkat tidak ditemukan",
			wantCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{err: tt.repoErr}
			svc := NewService(repo)

			err := svc.CreatePatient(context.Background(), tt.request)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ga mau error, tapi dapat: %v", err)
				}
			} else {
				if err == nil {
					t.Fatalf("mau error %q, tapi nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("pesan error = %q, mau %q", err.Error(), tt.wantErr)
				}
			}

			if repo.called != tt.wantCalled {
				t.Fatalf("repo dipanggil = %v, mau %v", repo.called, tt.wantCalled)
			}

			if tt.wantCalled && tt.repoErr == nil {
				want := tt.request.ToEntity()
				if repo.received != want {
					t.Errorf("data ke repo = %+v, mau %+v", repo.received, want)
				}
			}
		})
	}
}

func TestDeletePatient(t *testing.T) {
	tests := []struct {
		name       string
		id         int
		repoErr    error
		wantErr    string
		wantCalled bool
	}{
		{
			name:       "id valid diteruskan ke repo",
			id:         5,
			wantCalled: true,
		},
		{
			name:       "pasien tidak ditemukan diteruskan",
			id:         99,
			repoErr:    variabel.ErrPatientNotFound,
			wantErr:    "pasien tidak ditemukan",
			wantCalled: true,
		},
		{
			name:       "error 500 diteruskan",
			id:         8,
			repoErr:    errors.New("500 - gagal menghapus data pasien: koneksi putus"),
			wantErr:    "500 - gagal menghapus data pasien: koneksi putus",
			wantCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{err: tt.repoErr}
			svc := NewService(repo)

			err := svc.DeletePatient(context.Background(), tt.id)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ga mau error, tapi dapat: %v", err)
				}
			} else {
				if err == nil {
					t.Fatalf("mau error %q, tapi nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("pesan error = %q, mau %q", err.Error(), tt.wantErr)
				}
			}

			if repo.called != tt.wantCalled {
				t.Fatalf("repo dipanggil = %v, mau %v", repo.called, tt.wantCalled)
			}

			if repo.deletedID != tt.id {
				t.Errorf("id ke repo = %d, mau %d", repo.deletedID, tt.id)
			}
		})
	}
}
