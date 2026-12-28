package database

import (
	"database/sql"
	"fmt"
	"strconv"

	"rocket-invo/internal/models"
)

const invoiceColumns = `i.id, i.invoice_no, i.customer_id, COALESCE(c.name, ''),
	COALESCE(CAST(i.date AS TEXT), ''), i.subtotal, i.tax_rate, i.tax_amount, i.discount,
	i.total, COALESCE(i.notes, ''), i.status, COALESCE(CAST(i.created_at AS TEXT), '')`

const invoiceItemColumns = `id, invoice_id, product_id, COALESCE(product_name, ''),
	service_id, COALESCE(service_name, ''), COALESCE(item_type, 'product'),
	quantity, unit_price, total, COALESCE(rental_period, '')`

type rowQuerier interface {
	QueryRow(query string, args ...any) *sql.Row
}

func getSetting(q rowQuerier, key string) (string, error) {
	var value sql.NullString
	err := q.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return value.String, nil
}

func scanInvoice(s scanner) (models.Invoice, error) {
	var inv models.Invoice
	err := s.Scan(
		&inv.ID, &inv.InvoiceNo, &inv.CustomerID, &inv.CustomerName, &inv.Date,
		&inv.Subtotal, &inv.TaxRate, &inv.TaxAmount, &inv.Discount, &inv.Total,
		&inv.Notes, &inv.Status, &inv.CreatedAt,
	)
	inv.Items = make([]models.InvoiceItem, 0)
	return inv, err
}

func scanInvoiceItem(s scanner) (models.InvoiceItem, error) {
	var item models.InvoiceItem
	err := s.Scan(
		&item.ID, &item.InvoiceID, &item.ProductID, &item.ProductName,
		&item.ServiceID, &item.ServiceName, &item.ItemType,
		&item.Quantity, &item.UnitPrice, &item.Total, &item.RentalPeriod,
	)
	return item, err
}

func nullableInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

type InvoiceRepo struct {
	db *sql.DB
}

func NewInvoiceRepo(db *sql.DB) *InvoiceRepo {
	return &InvoiceRepo{db: db}
}

func (r *InvoiceRepo) GetAll() ([]models.Invoice, error) {
	rows, err := r.db.Query(
		`SELECT ` + invoiceColumns + `
		 FROM invoices i LEFT JOIN customers c ON i.customer_id = c.id
		 ORDER BY i.created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list invoices: %w", err)
	}
	defer rows.Close()

	invoices := make([]models.Invoice, 0)
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, fmt.Errorf("scan invoice: %w", err)
		}
		invoices = append(invoices, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate invoices: %w", err)
	}
	return invoices, nil
}

func (r *InvoiceRepo) GetByID(id int64) (models.Invoice, error) {
	row := r.db.QueryRow(
		`SELECT `+invoiceColumns+`
		 FROM invoices i LEFT JOIN customers c ON i.customer_id = c.id
		 WHERE i.id = ?`,
		id,
	)
	inv, err := scanInvoice(row)
	if err != nil {
		return models.Invoice{}, fmt.Errorf("get invoice %d: %w", id, err)
	}

	rows, err := r.db.Query(
		`SELECT `+invoiceItemColumns+` FROM invoice_items WHERE invoice_id = ? ORDER BY id`,
		id,
	)
	if err != nil {
		return models.Invoice{}, fmt.Errorf("list items for invoice %d: %w", id, err)
	}
	defer rows.Close()

	for rows.Next() {
		item, err := scanInvoiceItem(rows)
		if err != nil {
			return models.Invoice{}, fmt.Errorf("scan item for invoice %d: %w", id, err)
		}
		inv.Items = append(inv.Items, item)
	}
	if err := rows.Err(); err != nil {
		return models.Invoice{}, fmt.Errorf("iterate items for invoice %d: %w", id, err)
	}
	return inv, nil
}

func (r *InvoiceRepo) Create(data models.InvoiceInput) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin invoice transaction: %w", err)
	}
	defer tx.Rollback()

	prefix, err := getSetting(tx, "invoice_prefix")
	if err != nil {
		return 0, err
	}
	if prefix == "" {
		prefix = "INV-"
	}

	nextNumber := 1
	rawNext, err := getSetting(tx, "next_number")
	if err != nil {
		return 0, err
	}
	if rawNext != "" {
		if parsed, parseErr := strconv.Atoi(rawNext); parseErr == nil {
			nextNumber = parsed
		}
	}
	invoiceNo := fmt.Sprintf("%s%d", prefix, nextNumber)

	result, err := tx.Exec(
		`INSERT INTO invoices (invoice_no, customer_id, date, subtotal, tax_rate, tax_amount, discount, total, notes, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'unpaid')`,
		invoiceNo, nullableInt64(data.CustomerID), data.Date, data.Subtotal, data.TaxRate,
		data.TaxAmount, data.Discount, data.Total, data.Notes,
	)
	if err != nil {
		return 0, fmt.Errorf("create invoice: %w", err)
	}
	invoiceID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read invoice id: %w", err)
	}

	for _, item := range data.Items {
		itemType := item.ItemType
		if itemType == "" {
			if item.ServiceID != nil {
				itemType = "service"
			} else {
				itemType = "product"
			}
		}

		if _, err := tx.Exec(
			`INSERT INTO invoice_items (invoice_id, product_id, product_name, service_id, service_name, item_type, quantity, unit_price, total, rental_period)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			invoiceID, nullableInt64(item.ProductID), item.ProductName,
			nullableInt64(item.ServiceID), item.ServiceName, itemType,
			item.Quantity, item.UnitPrice, item.Total, item.RentalPeriod,
		); err != nil {
			return 0, fmt.Errorf("create invoice item: %w", err)
		}

		// Sellable product items (no rental period) deduct stock. Rentable
		// products and services keep stock intact.
		if itemType == "product" && item.ProductID != nil && item.RentalPeriod == "" {
			if _, err := tx.Exec(
				`UPDATE products SET stock_qty = stock_qty - ? WHERE id = ?`,
				item.Quantity, *item.ProductID,
			); err != nil {
				return 0, fmt.Errorf("deduct stock for product %d: %w", *item.ProductID, err)
			}
		}
	}

	if _, err := tx.Exec(
		`INSERT INTO settings (key, value) VALUES ('next_number', ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		strconv.Itoa(nextNumber+1),
	); err != nil {
		return 0, fmt.Errorf("update next invoice number: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit invoice: %w", err)
	}
	return invoiceID, nil
}

func (r *InvoiceRepo) UpdateStatus(id int64, status string) error {
	if status != "unpaid" && status != "paid" && status != "cancelled" {
		return fmt.Errorf("invalid invoice status %q", status)
	}
	result, err := r.db.Exec(`UPDATE invoices SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return fmt.Errorf("update invoice %d status: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated invoice %d: %w", id, err)
	}
	if affected == 0 {
		return fmt.Errorf("update invoice %d status: not found", id)
	}
	return nil
}

func (r *InvoiceRepo) Delete(id int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin invoice delete: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM invoice_items WHERE invoice_id = ?`, id); err != nil {
		return fmt.Errorf("delete items for invoice %d: %w", id, err)
	}
	result, err := tx.Exec(`DELETE FROM invoices WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete invoice %d: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted invoice %d: %w", id, err)
	}
	if affected == 0 {
		return fmt.Errorf("delete invoice %d: not found", id)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit invoice delete: %w", err)
	}
	return nil
}

func (r *InvoiceRepo) GetRecent(limit int) ([]models.Invoice, error) {
	rows, err := r.db.Query(
		`SELECT `+invoiceColumns+`
		 FROM invoices i LEFT JOIN customers c ON i.customer_id = c.id
		 ORDER BY i.created_at DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list recent invoices: %w", err)
	}
	defer rows.Close()

	invoices := make([]models.Invoice, 0)
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, fmt.Errorf("scan recent invoice: %w", err)
		}
		invoices = append(invoices, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recent invoices: %w", err)
	}
	return invoices, nil
}

type InvoiceStats struct {
	Total       int
	TotalSales  float64
	TotalPaid   float64
	TotalUnpaid float64
}

func (r *InvoiceRepo) GetStats() (InvoiceStats, error) {
	var stats InvoiceStats
	err := r.db.QueryRow(
		`SELECT
			COUNT(*),
			COALESCE(SUM(total), 0),
			COALESCE(SUM(CASE WHEN status = 'paid' THEN total ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'unpaid' THEN total ELSE 0 END), 0)
		 FROM invoices`,
	).Scan(&stats.Total, &stats.TotalSales, &stats.TotalPaid, &stats.TotalUnpaid)
	if err != nil {
		return InvoiceStats{}, fmt.Errorf("invoice statistics: %w", err)
	}
	return stats, nil
}
