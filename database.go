package main

import "database/sql"

func openDB() (*sql.DB, error) {
	connStr := "host=localhost port=5432 user=study password=study_password dbname=token_study sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}