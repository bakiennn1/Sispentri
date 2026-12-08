package config

import (
	"strings"
	"testing"
)

func TestConnectDBTanpaPassword(t *testing.T) {
	t.Setenv("DB_PASSWORD", "")

	_, err := ConnectDB()

	if err == nil {
		t.Fatalf("mau error, tapi nil")
	}

	if !strings.Contains(err.Error(), "DB_PASSWORD") {
		t.Errorf("error = %q, mau nyebut DB_PASSWORD", err.Error())
	}
}
