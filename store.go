package main

import (
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/jmoiron/sqlx"
)

type entry struct {
	ID          uuid.UUID `db:"id"`
	URL         string    `db:"url"`
	Description string    `db:"description"`
	ShowTime    time.Time `db:"show_time"`
}

func InsertEntry(db *sqlx.DB, e entry) error {
	tx := db.MustBegin()
	_, err := tx.NamedExec("INSERT INTO entries (id, url, description, show_time) VALUES (:id, :url, :description, :show_time)", &e)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

func GetLastUpdated(db *sqlx.DB) (time.Time, error) {
	var lastUpdated time.Time
	err := db.Get(&lastUpdated, "SELECT COALESCE(MAX(show_time), now()) FROM entries WHERE show_time < now()")
	return lastUpdated, err
}

func GetFeedEntries(db *sqlx.DB) ([]entry, error) {
	var entries []entry
	err := db.Select(&entries, "SELECT * FROM entries WHERE show_time < now() ORDER BY show_time DESC")
	if err != nil {
		return nil, err
	}

	return entries, nil
}
