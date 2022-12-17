package main

import "github.com/BurntSushi/migration"

var migrations = []migration.Migrator{}

func initial(tx migration.LimitedTx) error {
	_, err := tx.Exec(`
	CREATE TABLE urls (
		id uuid PRIMARY KEY,
		url string NOT NULL,
		description string,
		delay 

	)`)
}
