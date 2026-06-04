package main

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

func ConnectToDatabase(cfg *config) (*sql.DB, error) {
	y := cfg.db.yamlFile
	db, err := sql.Open("postgres", y.DSN())
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.db.maxOpenConns)
	db.SetMaxIdleConns(cfg.db.maxIdleConns)
	db.SetConnMaxIdleTime(cfg.db.maxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
