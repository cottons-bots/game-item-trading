package datamanagement

import (
	"database/sql"
	"fmt"
)

var catMap map[string][]int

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

func EnsureUser(db *sql.DB, uid string) error {
	_, err := db.Exec("INSERT OR IGNORE INTO users(user_id) VALUES (?)", uid)
	if err != nil {
		return err
	}
	return nil
}

func EraseUser(db *sql.DB, uid string) error {
	_, err := db.Exec("DELETE FROM users WHERE user_id = ?", uid)
	if err != nil {
		return err
	}
	return nil
}

func SyncWithJSON(db *sql.DB) error {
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
	CreateMapFromStruct()
	return nil
}

func AssignOwnership(db *sql.DB, uid string, id int, q int) error {
	_, err := db.Exec("INSERT INTO ownership(user_id, item_id, quantity) VALUES (?, ?, ?)", uid, id, q)
	if err != nil {
		return err
	}
	return nil
}

func UpdateOwnership(db *sql.DB, uid string, id int, q int) error {
	_, err := db.Exec("UPDATE ownership SET quantity = ? WHERE user_id = ? AND item_id = ?", q, uid, id)
	if err != nil {
		return err
	}
	return nil
}

func RemoveOwnership(db *sql.DB, uid string, id int) error {
	_, err := db.Exec("DELETE FROM ownership WHERE user_id = ? AND item_id = ?", uid, id)
	if err != nil {
		return err
	}
	return nil
}

func CreateMapOfCategories(db *sql.DB) map[string][]int {
	s := catsToSlice(db)
	catMap = make(map[string][]int)

	for _, c := range s {
		var ids []int
		rows, err := db.Query("SELECT item_id FROM item_categories WHERE category IS ? ORDER BY item_id ASC", c)
		if err != nil {
			fmt.Println(err)
		}
		defer rows.Close()


		for rows.Next() {
			var id int
			if err = rows.Scan(&id); err != nil {
				fmt.Println("Error scanning rows, aborting creating a map of categories:", err)
				return nil
			}
			ids = append(ids, id)
		}

		catMap[c] = ids

		if err = rows.Err(); err != nil {
			fmt.Println(err)
			return nil
		}
	}
	fmt.Println("Successfully created a map of categories")
	return catMap
}

func catsToSlice(db *sql.DB) []string {
	rows, err := db.Query("SELECT DISTINCT category FROM item_categories ORDER BY category ASC")
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var category string
		if err = rows.Scan(&category); err != nil {
			fmt.Println("Error scanning rows, aborting creating a map of categories:", err)
			return nil
		}
		categories = append(categories, category)
	}

	if err = rows.Err(); err != nil {
		fmt.Println(err)
		return nil
	}

	return categories
}
