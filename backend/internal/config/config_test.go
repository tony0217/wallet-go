package config_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/config"
)

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://user:secret@localhost/wallet")
	t.Setenv("DB_MAX_CONNS", "20")
	t.Setenv("DB_CONN_MAX_LIFETIME", "30m")
	t.Setenv("REQUEST_TIMEOUT", "10s")
	t.Setenv("LOCK_TIMEOUT", "1s")
	t.Setenv("ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")
}

func TestLoad(t *testing.T) {
	setValidEnv(t)

	got, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := config.Config{
		Port:              8080,
		DatabaseURL:       "postgres://user:secret@localhost/wallet",
		DBMaxConns:        20,
		DBConnMaxLifetime: 30 * time.Minute,
		RequestTimeout:    10 * time.Second,
		LockTimeout:       time.Second,
		AllowedOrigins:    []string{"http://localhost:3000", "http://127.0.0.1:3000"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoad_InvalidVariable(t *testing.T) {
	tests := []struct {
		name     string
		variable string
		value    string
	}{
		{"missing port", "PORT", ""},
		{"port is not a number", "PORT", "http"},
		{"missing database url", "DATABASE_URL", ""},
		{"missing max connections", "DB_MAX_CONNS", ""},
		{"zero connections would mean no limit", "DB_MAX_CONNS", "0"},
		{"lifetime without unit", "DB_CONN_MAX_LIFETIME", "30"},
		{"zero lifetime would mean no expiry", "DB_CONN_MAX_LIFETIME", "0s"},
		{"missing request timeout", "REQUEST_TIMEOUT", ""},
		{"missing allowed origins", "ALLOWED_ORIGINS", ""},
		{"zero lock timeout would mean waiting forever", "LOCK_TIMEOUT", "0s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tt.variable, tt.value)

			_, err := config.Load()
			if err == nil {
				t.Fatal("Load() error = nil, want an error")
			}
			if !strings.Contains(err.Error(), tt.variable) {
				t.Errorf("Load() error = %q, want it to name %s", err, tt.variable)
			}
		})
	}
}

func TestLoad_ReportsEveryProblemAtOnce(t *testing.T) {
	setValidEnv(t)
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")

	_, err := config.Load()
	if err == nil {
		t.Fatal("Load() error = nil, want an error")
	}
	for _, variable := range []string{"PORT", "DATABASE_URL"} {
		if !strings.Contains(err.Error(), variable) {
			t.Errorf("Load() error = %q, want it to name %s", err, variable)
		}
	}
}
