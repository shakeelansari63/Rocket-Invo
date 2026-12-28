package database

import (
	"database/sql"
	"fmt"
)

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		sku TEXT,
		description TEXT,
		type TEXT NOT NULL DEFAULT 'sellable',
		price REAL NOT NULL DEFAULT 0,
		cost REAL NOT NULL DEFAULT 0,
		rental_hourly REAL NOT NULL DEFAULT 0,
		rental_daily REAL NOT NULL DEFAULT 0,
		rental_monthly REAL NOT NULL DEFAULT 0,
		stock_qty INTEGER NOT NULL DEFAULT 0,
		min_stock INTEGER NOT NULL DEFAULT 0,
		category TEXT,
		supplier TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS customers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		phone TEXT,
		email TEXT,
		address TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS invoices (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		invoice_no TEXT NOT NULL,
		customer_id INTEGER REFERENCES customers(id),
		date TEXT NOT NULL,
		subtotal REAL NOT NULL DEFAULT 0,
		tax_rate REAL NOT NULL DEFAULT 0,
		tax_amount REAL NOT NULL DEFAULT 0,
		discount REAL NOT NULL DEFAULT 0,
		total REAL NOT NULL DEFAULT 0,
		notes TEXT,
		status TEXT NOT NULL DEFAULT 'unpaid',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS invoice_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		invoice_id INTEGER NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
		product_id INTEGER REFERENCES products(id),
		product_name TEXT NOT NULL,
		quantity INTEGER NOT NULL DEFAULT 1,
		unit_price REAL NOT NULL DEFAULT 0,
		total REAL NOT NULL DEFAULT 0,
		rental_period TEXT
	)`,
	`CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT
	)`,
	`CREATE TABLE IF NOT EXISTS services (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT,
		type TEXT NOT NULL DEFAULT 'time_based',
		hourly_rate REAL NOT NULL DEFAULT 0,
		daily_rate REAL NOT NULL DEFAULT 0,
		completion_price REAL NOT NULL DEFAULT 0,
		category TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,
	`ALTER TABLE invoice_items ADD COLUMN service_id INTEGER REFERENCES services(id)`,
	`ALTER TABLE invoice_items ADD COLUMN service_name TEXT`,
	`ALTER TABLE invoice_items ADD COLUMN item_type TEXT NOT NULL DEFAULT 'product'`,
}

var seedSettings = [][2]string{
	{"business_name", "My Business"},
	{"business_address", ""},
	{"business_phone", ""},
	{"business_email", ""},
	{"tax_rate", "10"},
	{"currency", "INR"},
	{"invoice_prefix", "INV-"},
	{"next_number", "1"},
}

func migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_version (version INTEGER PRIMARY KEY)`); err != nil {
		return fmt.Errorf("create schema_version table: %w", err)
	}

	var version int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_version`).Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}

	for version < len(migrations) {
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", version+1, err)
		}
		if _, err := tx.Exec(migrations[version]); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", version+1, err)
		}
		version++
		if _, err := tx.Exec(`INSERT OR REPLACE INTO schema_version (version) VALUES (?)`, version); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %d: %w", version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", version, err)
		}
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM settings`).Scan(&count); err != nil {
		return fmt.Errorf("count settings: %w", err)
	}

	if count == 0 {
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin settings seed: %w", err)
		}
		for _, setting := range seedSettings {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO settings (key, value) VALUES (?, ?)`, setting[0], setting[1]); err != nil {
				tx.Rollback()
				return fmt.Errorf("seed setting %q: %w", setting[0], err)
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit settings seed: %w", err)
		}
	}

	return nil
}
