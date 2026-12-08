package variabel

import "errors"

var (
	ErrDeviceNotFound  = errors.New("perangkat tidak ditemukan")
	ErrInvalidGender   = errors.New("gender harus 'Laki-laki' atau 'Perempuan'")
	ErrPatientNotFound = errors.New("pasien tidak ditemukan")
)
