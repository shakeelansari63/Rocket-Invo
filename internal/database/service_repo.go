package database

import (
	"database/sql"
	"fmt"
	"strings"

	"rocket-invo/internal/models"
)

const serviceColumns = `id, name, COALESCE(description, ''), COALESCE(type, 'time_based'),
	hourly_rate, daily_rate, completion_price, COALESCE(category, ''),
	COALESCE(CAST(created_at AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '')`

func scanService(s scanner) (models.Service, error) {
	var service models.Service
	err := s.Scan(
		&service.ID, &service.Name, &service.Description, &service.Type,
		&service.HourlyRate, &service.DailyRate, &service.CompletionPrice,
		&service.Category, &service.CreatedAt, &service.UpdatedAt,
	)
	return service, err
}

func validateServiceInput(name, serviceType string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("service name is required")
	}
	if serviceType != "time_based" && serviceType != "completion" {
		return fmt.Errorf("invalid service type %q", serviceType)
	}
	return nil
}

type ServiceRepo struct {
	db *sql.DB
}

func NewServiceRepo(db *sql.DB) *ServiceRepo {
	return &ServiceRepo{db: db}
}

func (r *ServiceRepo) GetAll() ([]models.Service, error) {
	rows, err := r.db.Query(`SELECT ` + serviceColumns + ` FROM services ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}
	defer rows.Close()

	services := make([]models.Service, 0)
	for rows.Next() {
		service, err := scanService(rows)
		if err != nil {
			return nil, fmt.Errorf("scan service: %w", err)
		}
		services = append(services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate services: %w", err)
	}
	return services, nil
}

func (r *ServiceRepo) GetByID(id int64) (models.Service, error) {
	row := r.db.QueryRow(`SELECT `+serviceColumns+` FROM services WHERE id = ?`, id)
	service, err := scanService(row)
	if err != nil {
		return models.Service{}, fmt.Errorf("get service %d: %w", id, err)
	}
	return service, nil
}

func (r *ServiceRepo) Create(data models.ServiceInput) (int64, error) {
	if err := validateServiceInput(data.Name, data.Type); err != nil {
		return 0, err
	}
	result, err := r.db.Exec(
		`INSERT INTO services (name, description, type, hourly_rate, daily_rate, completion_price, category)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		data.Name, data.Description, data.Type, data.HourlyRate, data.DailyRate,
		data.CompletionPrice, data.Category,
	)
	if err != nil {
		return 0, fmt.Errorf("create service: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read service id: %w", err)
	}
	return id, nil
}

func (r *ServiceRepo) Update(data models.Service) error {
	if err := validateServiceInput(data.Name, data.Type); err != nil {
		return err
	}
	result, err := r.db.Exec(
		`UPDATE services SET name = ?, description = ?, type = ?, hourly_rate = ?,
		 daily_rate = ?, completion_price = ?, category = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE id = ?`,
		data.Name, data.Description, data.Type, data.HourlyRate, data.DailyRate,
		data.CompletionPrice, data.Category, data.ID,
	)
	if err != nil {
		return fmt.Errorf("update service %d: %w", data.ID, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated service %d: %w", data.ID, err)
	}
	if affected == 0 {
		return fmt.Errorf("update service %d: not found", data.ID)
	}
	return nil
}

func (r *ServiceRepo) Delete(id int64) error {
	result, err := r.db.Exec(`DELETE FROM services WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete service %d: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted service %d: %w", id, err)
	}
	if affected == 0 {
		return fmt.Errorf("delete service %d: not found", id)
	}
	return nil
}

func (r *ServiceRepo) Search(query string) ([]models.Service, error) {
	like := "%" + query + "%"
	rows, err := r.db.Query(
		`SELECT `+serviceColumns+` FROM services
		 WHERE name LIKE ? OR COALESCE(description, '') LIKE ? OR COALESCE(category, '') LIKE ?
		 ORDER BY name`,
		like, like, like,
	)
	if err != nil {
		return nil, fmt.Errorf("search services: %w", err)
	}
	defer rows.Close()

	services := make([]models.Service, 0)
	for rows.Next() {
		service, err := scanService(rows)
		if err != nil {
			return nil, fmt.Errorf("scan service: %w", err)
		}
		services = append(services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate services: %w", err)
	}
	return services, nil
}
