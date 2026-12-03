package main

import (
	"database/sql"
)

// Intentionally vulnerable function - for CodeQL testing only.
func findUserUnsafe(db *sql.DB, username string) error {

	query := "SELECT * FROM users WHERE username = '" + username + "'"

	rows, err := db.Query(query)
	if err != nil {
		return err
	}
	defer rows.Close()

	return nil
}

// Secure version using parameterized queries.
func findUserSafe(db *sql.DB, username string) error {

	query := "SELECT * FROM users WHERE username = ?"

	rows, err := db.Query(query, username)
	if err != nil {
		return err
	}
	defer rows.Close()

	return nil
}
