package main

import "github.com/BurntSushi/migration"

func migrations() []migration.Migrator {
	return []migration.Migrator{createEntries}
}

func createEntries(tx migration.LimitedTx) error {
	_, err := tx.Exec("CREATE TABLE entries (url text, description text, show_time timestamp)")
	return err
}
