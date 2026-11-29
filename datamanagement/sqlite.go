package datamanagement

import (
	"database/sql"
	"fmt"
)

func UseDB(db *sql.DB, f string, uid string, id int, q int) error {
	err := ensureUser(db, uid)
	if err != nil {
		return err
	}
	if f == "sync" {
		err = syncWithJSON(db)
		if err != nil {
			return err
		}
	}
	if f == "add" {
		err = assignOwnership(db, uid, id, q)
		if err != nil {
			return err
		}
	}
	if f == "update" {
		err = updateOwnership(db, uid, id, q)
		if err != nil {
			return err
		}
	}
	if f == "remove" {
		err = removeOwnership(db, uid, id)
		if err != nil {
			return err
		}
	}

	return nil
}

func InitDB(db *sql.DB) error {
	execute1 := `CREATE TABLE IF NOT EXISTS items (
    	item_id INTEGER NOT NULL PRIMARY KEY,
    	name TEXT NOT NULL,
    	emoji_id TEXT
	);`
	execute2 := `CREATE TABLE IF NOT EXISTS item_categories (
    	item_id INTEGER NOT NULL,
    	category TEXT,
    	PRIMARY KEY (item_id, category),
    	FOREIGN KEY (item_id) REFERENCES items(item_id) ON DELETE CASCADE
	);`
	execute3 := `CREATE TABLE IF NOT EXISTS users (
    	user_id TEXT PRIMARY KEY,
    	first_use_date INTEGER NOT NULL DEFAULT (unixepoch())
	);`
	execute4 := `CREATE TABLE IF NOT EXISTS ownership (
    	user_id TEXT NOT NULL,
    	item_id INTEGER NOT NULL,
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
	fmt.Println("Database successfully initialized")
	return nil
}

func ensureUser(db *sql.DB, uid string) error {
	_, err := db.Exec("INSERT OR IGNORE INTO users(user_id) VALUES (?)", uid)
	if err != nil {
		return err
	}
	return nil
}

func syncWithJSON(db *sql.DB) error {
	s := ParseIndexJson()

	// this is so fucking confusing
	for _, i := range s.Items {
		// insert item data
		_, err := db.Exec("INSERT OR IGNORE INTO items(item_id, name, emoji_id) VALUES (?, ?, ?)", i.ItemID, i.ItemName, i.BotEmojiID)
		if err != nil {
			return err
		}
		// and here range thru the category slice
		for _, c := range i.ItemCategory {
			_, err = db.Exec("INSERT OR IGNORE INTO item_categories (item_id, category) VALUES (?, ?)", i.ItemID, c)
			if err != nil {
				return err
			}
		}
	}
	fmt.Println("Successfully synced item index with the database")
	return nil
}

func assignOwnership(db *sql.DB, uid string, id int, q int) error {
	_, err := db.Exec("INSERT INTO ownership(user_id, item_id, quantity) VALUES (?, ?, ?)", uid, id, q)
	if err != nil {
		return err
	}
	return nil
}

func updateOwnership(db *sql.DB, uid string, id int, q int) error {
	_, err := db.Exec("UPDATE ownership SET quantity = ? WHERE user_id = ? AND item_id = ?", q, uid, id)
	if err != nil {
		return err
	}
	return nil
}

func removeOwnership(db *sql.DB, uid string, id int) error {
	_, err := db.Exec("DELETE FROM ownership WHERE user_id = ? AND item_id = ?", uid, id)
	if err != nil {
		return err
	}
	return nil
}