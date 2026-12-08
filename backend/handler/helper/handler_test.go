package handlerHelper

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	variabel "sispentri/backend/models/var"
)

func TestWriteError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "perangkat tidak ditemukan jadi 404",
			err:         variabel.ErrDeviceNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "perangkat tidak ditemukan",
		},
		{
			name:        "pasien tidak ditemukan jadi 404",
			err:         variabel.ErrPatientNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "pasien tidak ditemukan",
		},
		{
			name:        "error berisi 500 jadi 500",
			err:         errors.New("500 - gagal menyimpan data pasien: koneksi putus"),
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "ada permasalahan",
		},
		{
			name:        "error validasi jadi 400",
			err:         errors.New("panjang nama minimal 3"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "panjang nama minimal 3",
		},
		{
			name:        "gender invalid jadi 400",
			err:         variabel.ErrInvalidGender,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "gender harus 'Laki-laki' atau 'Perempuan'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/patients", nil).WithContext(context.Background())

			WriteError(c, tt.err)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, mau %d", rec.Code, tt.wantStatus)
			}

			want := `{"message":"` + tt.wantMessage + `"}`
			if got := rec.Body.String(); got != want {
				t.Errorf("body = %s, mau %s", got, want)
			}
		})
	}
}
