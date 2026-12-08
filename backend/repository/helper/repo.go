package repoHelper

import (
	"fmt"
	variabel "sispentri/backend/models/var"

	"github.com/jackc/pgx/v5/pgconn"
)

func ValidateErrRepo(err error, pgerr *pgconn.PgError) error {
	if pgerr == nil {
		return fmt.Errorf("500 - %w", err)
	}

	switch pgerr.Code {
	case "23503":
		return variabel.ErrDeviceNotFound
	case "23514":
		return variabel.ErrInvalidGender
	default:
		return fmt.Errorf("500 - %w", err)
	}
}
