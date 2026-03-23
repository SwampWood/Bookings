package repository

import (
	"github.com/avito-internships/test-backend-1-SwampWood/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func NewPostgressDB(config config.Config) (*sqlx.DB, error) {
	db, err := sqlx.Open("pgx", config.DatabaseURL)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}
