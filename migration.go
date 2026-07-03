package main

import "github.com/BurntSushi/migration"

func migrations() []migration.Migrator {
	return []migration.Migrator{
		createEntries,
		addPK,
		addShowTimeIndex,
	}
}

func createEntries(tx migration.LimitedTx) error {
	_, err := tx.Exec("CREATE TABLE entries (url text, description text, show_time timestamp)")
	return err
}

func addPK(tx migration.LimitedTx) error {
	_, err := tx.Exec("ALTER TABLE entries ADD COLUMN id uuid DEFAULT gen_random_uuid() PRIMARY KEY")
	return err
}

func addShowTimeIndex(tx migration.LimitedTx) error {
	_, err := tx.Exec("CREATE INDEX IF NOT EXISTS idx_show_time ON entries (show_time)")
	return err
}
