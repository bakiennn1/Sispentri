package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"sispentri/backend/models/dto"
	variabel "sispentri/backend/models/var"
)

type fakeService struct {
	err       error
	called    bool
	received  dto.PatientRequest
	deletedID int
}

func (f *fakeService) CreatePatient(ctx context.Context, data dto.PatientRequest) error {
	f.called = true
	f.received = data
	return f.err
}

func (f *fakeService) DeletePatient(ctx context.Context, idPatient int) error {
	f.called = true
	f.deletedID = idPatient
	return f.err
}

func TestPatientHandlerCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		body         string
		serviceErr   error
		wantStatus   int
		wantMessage  string
		wantCalled   bool
		wantName     string
		wantGender   string
		wantDeviceID int
	}{
		{
			name:         "data valid",
			body:         `{"name":"Budi Santoso","gender":"Laki-laki","device_id":1}`,
			wantStatus:   http.StatusCreated,
			wantMessage:  "pasien berhasil ditambahkan",
			wantCalled:   true,
			wantName:     "Budi Santoso",
			wantGender:   "Laki-laki",
			wantDeviceID: 1,
		},
		{
			name:        "json rusak",
			body:        `{"name":`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "data yang dikirim tidak valid",
			wantCalled:  false,
		},
		{
			name:        "field wajib kosong",
			body:        `{}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "data yang dikirim tidak valid",
			wantCalled:  false,
		},
		{
			name:        "gender tidak sesuai aturan",
			body:        `{"name":"Budi Santoso","gender":"L","device_id":1}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "data yang dikirim tidak valid",
			wantCalled:  false,
		},
		{
			name:        "perangkat tidak ditemukan",
			body:        `{"name":"Budi Santoso","gender":"Perempuan","device_id":99}`,
			serviceErr:  variabel.ErrDeviceNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "perangkat tidak ditemukan",
			wantCalled:  true,
		},
		{
			name:        "error validasi dari service",
			body:        `{"name":"Budi Santoso","gender":"Perempuan","device_id":1}`,
			serviceErr:  errors.New("panjang nama minimal 3"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "panjang nama minimal 3",
			wantCalled:  true,
		},
		{
			name:        "error sistem dari repository",
			body:        `{"name":"Budi Santoso","gender":"Perempuan","device_id":1}`,
			serviceErr:  errors.New("500 - gagal menyimpan data pasien: koneksi putus"),
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "ada permasalahan",
			wantCalled:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeService{err: tt.serviceErr}
			h := NewPatientHandler(fake)

			router := gin.New()
			router.POST("/patients", h.Create)

			req := httptest.NewRequest(http.MethodPost, "/patients", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, mau %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			var resp map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("response bukan json valid: %v (body: %s)", err, rec.Body.String())
			}

			if resp["message"] != tt.wantMessage {
				t.Errorf("message = %q, mau %q", resp["message"], tt.wantMessage)
			}

			if fake.called != tt.wantCalled {
				t.Fatalf("service dipanggil = %v, mau %v", fake.called, tt.wantCalled)
			}

			if tt.wantCalled && tt.wantStatus == http.StatusCreated {
				if fake.received.Name != tt.wantName {
					t.Errorf("name = %q, mau %q", fake.received.Name, tt.wantName)
				}
				if fake.received.Gender != tt.wantGender {
					t.Errorf("gender = %q, mau %q", fake.received.Gender, tt.wantGender)
				}
				if fake.received.Device_id != tt.wantDeviceID {
					t.Errorf("device_id = %d, mau %d", fake.received.Device_id, tt.wantDeviceID)
				}
			}
		})
	}
}

func TestPatientHandlerDelete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		idParam     string
		serviceErr  error
		wantStatus  int
		wantMessage string
		wantCalled  bool
		wantID      int
	}{
		{
			name:        "hapus berhasil",
			idParam:     "5",
			wantStatus:  http.StatusOK,
			wantMessage: "berhasil menghapus pasien",
			wantCalled:  true,
			wantID:      5,
		},
		{
			name:        "id bukan angka",
			idParam:     "abc",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "id patient tidak valid, pastikan angka",
			wantCalled:  false,
		},
		{
			name:        "id desimal",
			idParam:     "1.5",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "id patient tidak valid, pastikan angka",
			wantCalled:  false,
		},
		{
			name:        "pasien tidak ditemukan",
			idParam:     "99",
			serviceErr:  variabel.ErrPatientNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "pasien tidak ditemukan",
			wantCalled:  true,
			wantID:      99,
		},
		{
			name:        "error bisnis dari service",
			idParam:     "7",
			serviceErr:  errors.New("pasien masih dirawat, tidak bisa dihapus"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "pasien masih dirawat, tidak bisa dihapus",
			wantCalled:  true,
			wantID:      7,
		},
		{
			name:        "error sistem dari repository",
			idParam:     "8",
			serviceErr:  errors.New("500 - gagal menghapus data pasien: koneksi putus"),
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "ada permasalahan",
			wantCalled:  true,
			wantID:      8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeService{err: tt.serviceErr}
			h := NewPatientHandler(fake)

			router := gin.New()
			router.DELETE("/patients/:id", h.Delete)

			req := httptest.NewRequest(http.MethodDelete, "/patients/"+tt.idParam, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, mau %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			var resp map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("response bukan json valid: %v (body: %s)", err, rec.Body.String())
			}

			if resp["message"] != tt.wantMessage {
				t.Errorf("message = %q, mau %q", resp["message"], tt.wantMessage)
			}

			if fake.called != tt.wantCalled {
				t.Fatalf("service dipanggil = %v, mau %v", fake.called, tt.wantCalled)
			}

			if tt.wantCalled && fake.deletedID != tt.wantID {
				t.Errorf("id ke service = %d, mau %d", fake.deletedID, tt.wantID)
			}
		})
	}
}
