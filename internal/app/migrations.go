package app

import (
	"database/sql"
	"fmt"
)

// migrateLegacyColumns переименовывает старые MAX-колонки в Telegram-колонки.
func migrateLegacyColumns(db *sql.DB) error {
	for _, table := range []string{"sessions", "consultations"} {
		old, err := hasColumn(db, table, "core_user_id")
		if err != nil {
			return err
		}
		if !old {
			continue
		}
		if _, err := db.Exec(fmt.Sprintf("ALTER TABLE %s RENAME COLUMN core_user_id TO telegram_user_id", table)); err != nil {
			return fmt.Errorf("миграция %s.core_user_id: %w", table, err)
		}
	}
	return nil
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notNull, pk int
		var defaultValue any
		if err := rows.Scan(&cid, &name, &ctype, &notNull, &defaultValue, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}
