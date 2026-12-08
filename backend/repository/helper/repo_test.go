package repoHelper

import (
	"errors"
	"strings"
	"testing"

	variabel "sispentri/backend/models/var"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestValidateErrRepo(t *testing.T) {
	baseErr := errors.New("gagal insert")

	tests := []struct {
		name      string
		pgerr     *pgconn.PgError
		wantIs    error
		wantExact string
		wantPfx   string
	}{
		{
			name:    "foreign key jadi ErrDeviceNotFound",
			pgerr:   &pgconn.PgError{Code: "23503"},
			wantIs:  variabel.ErrDeviceNotFound,
			wantPfx: "",
		},
		{
			name:    "check constraint jadi ErrInvalidGender",
			pgerr:   &pgconn.PgError{Code: "23514"},
			wantIs:  variabel.ErrInvalidGender,
			wantPfx: "",
		},
		{
			name:    "kode lain jadi error 500",
			pgerr:   &pgconn.PgError{Code: "42P01"},
			wantPfx: "500 - gagal insert",
		},
		{
			name:    "pgerr nil jadi error 500",
			pgerr:   nil,
			wantPfx: "500 - gagal insert",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateErrRepo(baseErr, tt.pgerr)

			if got == nil {
				t.Fatalf("mau error, tapi nil")
			}

			if tt.wantIs != nil {
				if !errors.Is(got, tt.wantIs) {
					t.Fatalf("error = %v, mau errors.Is ke %v", got, tt.wantIs)
				}
				return
			}

			if !strings.HasPrefix(got.Error(), tt.wantPfx) {
				t.Errorf("error = %q, mau berawalan %q", got.Error(), tt.wantPfx)
			}

			if !errors.Is(got, baseErr) {
				t.Errorf("error asli ga kebungkus, dapat: %v", got)
			}
		})
	}
}
