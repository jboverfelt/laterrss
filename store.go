package main

import (
	"time"

	"github.com/jmoiron/sqlx"
)

type entry struct {
	URL         string    `db:"url"`
	Description string    `db:"description"`
	ShowTime    time.Time `db:"show_time"`
}

func InsertEntry(db *sqlx.DB, e entry) error {
	tx := db.MustBegin()
	_, err := tx.NamedExec("INSERT INTO entries (url, description, show_time) VALUES (:url, :description, :show_time)", &e)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

func GetFeedEntries(db *sqlx.DB) ([]entry, error) {
	var entries []entry
	err := db.Select(&entries, "SELECT * FROM entries WHERE show_time < now() ORDER BY show_time DESC")
	if err != nil {
		return nil, err
	}

	return entries, nil
}
