// Package config lee la configuración del servicio desde variables de entorno.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config reúne los valores que cambian entre entornos.
type Config struct {
	Port              int
	DatabaseURL       string
	DBMaxConns        int
	DBConnMaxLifetime time.Duration
	RequestTimeout    time.Duration
	LockTimeout       time.Duration
	AllowedOrigins    []string
}

// Load exige todas las variables e informa todos los problemas a la vez.
func Load() (Config, error) {
	port, portErr := positiveInt("PORT")
	databaseURL, databaseURLErr := required("DATABASE_URL")
	maxConns, maxConnsErr := positiveInt("DB_MAX_CONNS")
	connMaxLifetime, connMaxLifetimeErr := positiveDuration("DB_CONN_MAX_LIFETIME")
	requestTimeout, requestTimeoutErr := positiveDuration("REQUEST_TIMEOUT")
	lockTimeout, lockTimeoutErr := positiveDuration("LOCK_TIMEOUT")
	allowedOrigins, allowedOriginsErr := required("ALLOWED_ORIGINS")

	if err := errors.Join(portErr, databaseURLErr, maxConnsErr, connMaxLifetimeErr, requestTimeoutErr, lockTimeoutErr, allowedOriginsErr); err != nil {
		return Config{}, err
	}

	return Config{
		Port:              port,
		DatabaseURL:       databaseURL,
		DBMaxConns:        maxConns,
		DBConnMaxLifetime: connMaxLifetime,
		RequestTimeout:    requestTimeout,
		LockTimeout:       lockTimeout,
		AllowedOrigins:    strings.Split(allowedOrigins, ","),
	}, nil
}

func required(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

func positiveInt(name string) (int, error) {
	value, err := required(name)
	if err != nil {
		return 0, err
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", name, err)
	}
	if number <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", name)
	}
	return number, nil
}

func positiveDuration(name string) (time.Duration, error) {
	value, err := required(name)
	if err != nil {
		return 0, err
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration such as 30m: %w", name, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", name)
	}
	return duration, nil
}
