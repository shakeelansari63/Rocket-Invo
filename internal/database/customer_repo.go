package database

import (
	"database/sql"
	"fmt"

	"rocket-invo/internal/models"
)

const customerColumns = `id, name, COALESCE(phone, ''), COALESCE(email, ''),
	COALESCE(address, ''), COALESCE(CAST(created_at AS TEXT), '')`

func scanCustomer(s scanner) (models.Customer, error) {
	var c models.Customer
	err := s.Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.Address, &c.CreatedAt)
	return c, err
}

type CustomerRepo struct {
	db *sql.DB
}

func NewCustomerRepo(db *sql.DB) *CustomerRepo {
	return &CustomerRepo{db: db}
}

func (r *CustomerRepo) GetAll() ([]models.Customer, error) {
	rows, err := r.db.Query(`SELECT ` + customerColumns + ` FROM customers ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list customers: %w", err)
	}
	defer rows.Close()

	customers := make([]models.Customer, 0)
	for rows.Next() {
		c, err := scanCustomer(rows)
		if err != nil {
			return nil, fmt.Errorf("scan customer: %w", err)
		}
		customers = append(customers, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate customers: %w", err)
	}
	return customers, nil
}

func (r *CustomerRepo) GetByID(id int64) (models.Customer, error) {
	row := r.db.QueryRow(`SELECT `+customerColumns+` FROM customers WHERE id = ?`, id)
	c, err := scanCustomer(row)
	if err != nil {
		return models.Customer{}, fmt.Errorf("get customer %d: %w", id, err)
	}
	return c, nil
}

func (r *CustomerRepo) Create(data models.CustomerInput) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO customers (name, phone, email, address) VALUES (?, ?, ?, ?)`,
		data.Name, data.Phone, data.Email, data.Address,
	)
	if err != nil {
		return 0, fmt.Errorf("create customer: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read customer id: %w", err)
	}
	return id, nil
}

func (r *CustomerRepo) Update(data models.Customer) error {
	result, err := r.db.Exec(
		`UPDATE customers SET name = ?, phone = ?, email = ?, address = ? WHERE id = ?`,
		data.Name, data.Phone, data.Email, data.Address, data.ID,
	)
	if err != nil {
		return fmt.Errorf("update customer %d: %w", data.ID, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated customer %d: %w", data.ID, err)
	}
	if affected == 0 {
		return fmt.Errorf("update customer %d: not found", data.ID)
	}
	return nil
}

func (r *CustomerRepo) Delete(id int64) error {
	result, err := r.db.Exec(`DELETE FROM customers WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete customer %d: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted customer %d: %w", id, err)
	}
	if affected == 0 {
		return fmt.Errorf("delete customer %d: not found", id)
	}
	return nil
}
