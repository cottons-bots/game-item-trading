package datamanagement

import (
	"database/sql"
	"errors"
	"os"

	_ "github.com/glebarez/go-sqlite"
)

func UseDB(db *sql.DB, a string, uid string) error {
	// if a == "newUser" {
	// 	err := newUser(uid)
	// 	if err != nil {
	// 		return err
	// 	}
	// }

	return nil
}

func CheckDBExist() bool {
	if _, err := os.Stat("./data.db"); errors.Is(err, os.ErrNotExist) {
		return false
	}
	return true
}

func InitDB(db *sql.DB) error {
	execute1 := `CREATE TABLE items (
    	item_id INTEGER NOT NULL PRIMARY KEY,
    	name TEXT NOT NULL,
    	emoji_id TEXT
	);`
	execute2 := `CREATE TABLE item_categories (
    	item_id INTEGER NOT NULL,
    	category TEXT,
    	PRIMARY KEY (item_id, category),
    	FOREIGN KEY (item_id) REFERENCES items(item_id) ON DELETE CASCADE
	);`
	execute3 := `CREATE TABLE users (
    	user_id TEXT PRIMARY KEY,
    	first_use_date TEXT NOT NULL DEFAULT 0 CHECK (first_use_date >= 0)
	);`
	execute4 := `CREATE TABLE ownership (
    	user_id TEXT NOT NULL,
    	item_id TEXT NOT NULL,
    	quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    	PRIMARY KEY (user_id, item_id),
    	FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE,
    	FOREIGN KEY (item_id) REFERENCES items(item_id) ON DELETE CASCADE
	);`

	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return err
	}
	if _, err := db.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		return err
	}
	if _, err := db.Exec(execute1); err != nil {
		return err
	}
	if _, err := db.Exec(execute2); err != nil {
		return err
	}
	if _, err := db.Exec(execute3); err != nil {
		return err
	}
	if _, err := db.Exec(execute4); err != nil {
		return err
	}
	return nil
}

// func newUser(uid string) error {
//
//
// 	return nil
// }