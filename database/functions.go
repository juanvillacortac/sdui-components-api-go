package database

import "github.com/jmoiron/sqlx"

func Instance() *sqlx.DB {
	return db
}
