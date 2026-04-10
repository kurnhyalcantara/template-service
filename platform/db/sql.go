package db

import (
	"context"
	"database/sql"

	"github.com/koer/koer-module/pkg/config"
	"github.com/koer/koer-module/pkg/connection"
)

type SQL struct {
	DB *sql.DB
}

func NewPostgreSQL(cfg config.PostgreSQLConfig) (*SQL, error) {
	db, err := connection.NewPostgreSQLClient(cfg)
	if err != nil {
		return nil, err
	}
	return &SQL{DB: db}, nil
}

func (s *SQL) Ping(ctx context.Context) error {
	return s.DB.PingContext(ctx)
}

func (s *SQL) Close() error {
	return s.DB.Close()
}
