package main

import (
	"database/sql"

	"rocket-invo/internal/database"
	"rocket-invo/internal/models"
)

type DashboardService struct {
	products *database.ProductRepo
	services *database.ServiceRepo
	invoices *database.InvoiceRepo
}

func NewDashboardService(db *sql.DB) *DashboardService {
	return &DashboardService{
		products: database.NewProductRepo(db),
		services: database.NewServiceRepo(db),
		invoices: database.NewInvoiceRepo(db),
	}
}

func (s *DashboardService) GetDashboardStats() (models.DashboardStats, error) {
	products, err := s.products.GetAll()
	if err != nil {
		return models.DashboardStats{}, err
	}
	invoices, err := s.invoices.GetAll()
	if err != nil {
		return models.DashboardStats{}, err
	}
	services, err := s.services.GetAll()
	if err != nil {
		return models.DashboardStats{}, err
	}
	lowStock, err := s.products.GetLowStock()
	if err != nil {
		return models.DashboardStats{}, err
	}
	recentInvoices, err := s.invoices.GetRecent(5)
	if err != nil {
		return models.DashboardStats{}, err
	}

	return models.DashboardStats{
		TotalProducts:    len(products),
		TotalServices:    len(services),
		TotalInvoices:    len(invoices),
		LowStockCount:    len(lowStock),
		RecentInvoices:   recentInvoices,
		LowStockProducts: lowStock,
	}, nil
}

func (s *DashboardService) GetReport() (models.ReportData, error) {
	stats, err := s.invoices.GetStats()
	if err != nil {
		return models.ReportData{}, err
	}
	products, err := s.products.GetAll()
	if err != nil {
		return models.ReportData{}, err
	}

	totalStockUnits := 0
	inventoryValue := 0.0
	for _, p := range products {
		totalStockUnits += p.StockQty
		inventoryValue += float64(p.StockQty) * p.Cost
	}

	return models.ReportData{
		SalesSummary: models.SalesSummary{
			TotalInvoices: stats.Total,
			TotalSales:    stats.TotalSales,
			TotalPaid:     stats.TotalPaid,
			TotalUnpaid:   stats.TotalUnpaid,
		},
		InventorySummary: models.InventorySummary{
			TotalProducts:   len(products),
			TotalStockUnits: totalStockUnits,
			InventoryValue:  inventoryValue,
		},
	}, nil
}

type CustomerService struct {
	repo *database.CustomerRepo
}

func NewCustomerService(db *sql.DB) *CustomerService {
	return &CustomerService{repo: database.NewCustomerRepo(db)}
}

func (s *CustomerService) GetAll() ([]models.Customer, error) {
	return s.repo.GetAll()
}

func (s *CustomerService) GetByID(id int64) (models.Customer, error) {
	return s.repo.GetByID(id)
}

func (s *CustomerService) Create(data models.CustomerInput) (int64, error) {
	return s.repo.Create(data)
}

func (s *CustomerService) Update(data models.Customer) error {
	return s.repo.Update(data)
}

func (s *CustomerService) Delete(id int64) error {
	return s.repo.Delete(id)
}

type ProductService struct {
	repo *database.ProductRepo
}

func NewProductService(db *sql.DB) *ProductService {
	return &ProductService{repo: database.NewProductRepo(db)}
}

func (s *ProductService) GetAll() ([]models.Product, error) {
	return s.repo.GetAll()
}

func (s *ProductService) GetByID(id int64) (models.Product, error) {
	return s.repo.GetByID(id)
}

func (s *ProductService) Create(data models.ProductInput) (int64, error) {
	return s.repo.Create(data)
}

func (s *ProductService) Update(data models.Product) error {
	return s.repo.Update(data)
}

func (s *ProductService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func (s *ProductService) Search(query string) ([]models.Product, error) {
	return s.repo.Search(query)
}

func (s *ProductService) GetLowStock() ([]models.Product, error) {
	return s.repo.GetLowStock()
}

type ServiceService struct {
	repo *database.ServiceRepo
}

func NewServiceService(db *sql.DB) *ServiceService {
	return &ServiceService{repo: database.NewServiceRepo(db)}
}

func (s *ServiceService) GetAll() ([]models.Service, error) {
	return s.repo.GetAll()
}

func (s *ServiceService) GetByID(id int64) (models.Service, error) {
	return s.repo.GetByID(id)
}

func (s *ServiceService) Create(data models.ServiceInput) (int64, error) {
	return s.repo.Create(data)
}

func (s *ServiceService) Update(data models.Service) error {
	return s.repo.Update(data)
}

func (s *ServiceService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func (s *ServiceService) Search(query string) ([]models.Service, error) {
	return s.repo.Search(query)
}

type InvoiceService struct {
	repo *database.InvoiceRepo
}

func NewInvoiceService(db *sql.DB) *InvoiceService {
	return &InvoiceService{repo: database.NewInvoiceRepo(db)}
}

func (s *InvoiceService) GetAll() ([]models.Invoice, error) {
	return s.repo.GetAll()
}

func (s *InvoiceService) GetByID(id int64) (models.Invoice, error) {
	return s.repo.GetByID(id)
}

func (s *InvoiceService) Create(data models.InvoiceInput) (int64, error) {
	return s.repo.Create(data)
}

func (s *InvoiceService) UpdateStatus(id int64, status string) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *InvoiceService) Delete(id int64) error {
	return s.repo.Delete(id)
}

type SettingsService struct {
	repo *database.SettingsRepo
}

func NewSettingsService(db *sql.DB) *SettingsService {
	return &SettingsService{repo: database.NewSettingsRepo(db)}
}

func (s *SettingsService) GetAll() (map[string]string, error) {
	return s.repo.GetAll()
}

func (s *SettingsService) Set(key, value string) error {
	return s.repo.Set(key, value)
}
