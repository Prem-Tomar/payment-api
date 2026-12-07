package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Prem-Tomar/payment-api/internal/config"
)

func open(
	ctx context.Context , cfg config.DatabaseConfig,
) (*sql.DB, error) {
	
	if strings.TrimSpace(cfg.URL) == "" {
		return nil , fmt.Errorf("DATABASE_URL is required")
	}

	if cfg.MaxOpenConns <1 {
		return nil, fmt.Errorf("maximum open connections must be at least 1")
	}

	if cfg.MaxIdleConns < 0 || cfg.MaxIdleConns > cfg.MaxOpenConns {
		return nil, fmt.Errorf("connection maximjum lifetime must be positive")
	}

	if cfg.PingTimeout <= 0 {
		return nil , fmt.Errorf("ping timeout must be positive")
	}

	db, err := sql.Open("pgx" , cfg.URL) 
	if err != nil {
		return nil, fmt.Errorf("open PostgresSQL databse : %w" , err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	pingCtx, cancel := context.WithTimeout(
		ctx, cfg.PingTimeout,
	)
	defer cancel()
	
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping PostgresSQL database: %w", err)
	}

	return db, nil

} 
	
