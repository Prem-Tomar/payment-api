package config

import (
	"fmt"
	"time"
)

type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	PingTimeout     time.Duration
}

func LoadDatabase() (DatabaseConfig, error) {
	maxOpenConns, err := getIntEnv("DB_MAX_OPEN_CONNS", 10)
	if err != nil {
		return DatabaseConfig{}, err
	}

	maxIdleConns, err := getIntEnv("DB_MAX_IDLE_CONNS", 5)
	if err != nil {
		return DatabaseConfig{}, err
	}

	connMaxLifetime, err := getDurationEnv(
		"DB_CONN_MAX_LIFETIME",
		30*time.Minute,
	)

	if err != nil {
		return DatabaseConfig{}, err
	}
	pingTimeout, err := getDurationEnv(
		"DB_PING_TIMEOUT",
		5*time.Second,
	)
	if err != nil {
		return DatabaseConfig{}, err
	}

	if maxOpenConns < 1 {
		return DatabaseConfig{}, fmt.Errorf(
			"DB_MAX_OPEN_CONNS must be at least 1",
		)
	}

	if maxIdleConns < 0 || maxIdleConns > maxOpenConns {
		return DatabaseConfig{}, fmt.Errorf(
			"DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS",
		)
	}
	return DatabaseConfig{
		URL:             getEnv("DATABASE_URL", ""),
		MaxOpenConns:    maxOpenConns,
		MaxIdleConns:    maxIdleConns,
		ConnMaxLifetime: connMaxLifetime,
		PingTimeout:     pingTimeout,
	}, nil

}
