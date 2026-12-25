package database

import (
	"database/sql"
	"fmt"

	"rocket-invo/internal/models"
)

const productColumns = `id, name, COALESCE(sku, ''), COALESCE(description, ''), COALESCE(type, 'sellable'),
	price, cost, rental_hourly, rental_daily, rental_monthly, stock_qty, min_stock,
	COALESCE(category, ''), COALESCE(supplier, ''),
	COALESCE(CAST(created_at AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '')`

type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(s scanner) (models.Product, error) {
	var p models.Product
	err := s.Scan(
		&p.ID, &p.Name, &p.SKU, &p.Description, &p.Type,
		&p.Price, &p.Cost, &p.RentalHourly, &p.RentalDaily, &p.RentalMonthly,
		&p.StockQty, &p.MinStock, &p.Category, &p.Supplier, &p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

type ProductRepo struct {
	db *sql.DB
}

func NewProductRepo(db *sql.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

func (r *ProductRepo) GetAll() ([]models.Product, error) {
	rows, err := r.db.Query(`SELECT ` + productColumns + ` FROM products ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return products, nil
}

func (r *ProductRepo) GetByID(id int64) (models.Product, error) {
	row := r.db.QueryRow(`SELECT `+productColumns+` FROM products WHERE id = ?`, id)
	p, err := scanProduct(row)
	if err != nil {
		return models.Product{}, fmt.Errorf("get product %d: %w", id, err)
	}
	return p, nil
}

func (r *ProductRepo) Create(data models.ProductInput) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO products (name, sku, description, type, price, cost, rental_hourly, rental_daily, rental_monthly, stock_qty, min_stock, category, supplier)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		data.Name, data.SKU, data.Description, data.Type, data.Price, data.Cost,
		data.RentalHourly, data.RentalDaily, data.RentalMonthly,
		data.StockQty, data.MinStock, data.Category, data.Supplier,
	)
	if err != nil {
		return 0, fmt.Errorf("create product: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read product id: %w", err)
	}
	return id, nil
}

func (r *ProductRepo) Update(data models.Product) error {
	result, err := r.db.Exec(
		`UPDATE products SET name = ?, sku = ?, description = ?, type = ?, price = ?, cost = ?,
		 rental_hourly = ?, rental_daily = ?, rental_monthly = ?,
		 stock_qty = ?, min_stock = ?, category = ?, supplier = ?,
		 updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		data.Name, data.SKU, data.Description, data.Type, data.Price, data.Cost,
		data.RentalHourly, data.RentalDaily, data.RentalMonthly,
		data.StockQty, data.MinStock, data.Category, data.Supplier, data.ID,
	)
	if err != nil {
		return fmt.Errorf("update product %d: %w", data.ID, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated product %d: %w", data.ID, err)
	}
	if affected == 0 {
		return fmt.Errorf("update product %d: not found", data.ID)
	}
	return nil
}

func (r *ProductRepo) Delete(id int64) error {
	result, err := r.db.Exec(`DELETE FROM products WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete product %d: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted product %d: %w", id, err)
	}
	if affected == 0 {
		return fmt.Errorf("delete product %d: not found", id)
	}
	return nil
}

func (r *ProductRepo) Search(query string) ([]models.Product, error) {
	like := "%" + query + "%"
	rows, err := r.db.Query(
		`SELECT `+productColumns+` FROM products
		 WHERE name LIKE ? OR COALESCE(sku, '') LIKE ? OR COALESCE(category, '') LIKE ?
		 ORDER BY name`,
		like, like, like,
	)
	if err != nil {
		return nil, fmt.Errorf("search products: %w", err)
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return products, nil
}

func (r *ProductRepo) GetLowStock() ([]models.Product, error) {
	rows, err := r.db.Query(
		`SELECT ` + productColumns + ` FROM products
		 WHERE stock_qty <= min_stock AND min_stock > 0 ORDER BY stock_qty`,
	)
	if err != nil {
		return nil, fmt.Errorf("list low stock products: %w", err)
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("scan low stock product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate low stock products: %w", err)
	}
	return products, nil
}
