package main

import "github.com/BurntSushi/migration"

func migrations() []migration.Migrator {
	return []migration.Migrator{
		createEntries,
		addPK,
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
