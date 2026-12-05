package model

import "database/sql"

type Store struct {
	DB *sql.DB
}
