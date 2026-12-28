package database

import (
	"path/filepath"
	"testing"

	"rocket-invo/internal/models"
)

func TestRepositories(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	settingsRepo := NewSettingsRepo(db)
	settings, err := settingsRepo.GetAll()
	if err != nil {
		t.Fatalf("GetAll settings: %v", err)
	}
	if settings["invoice_prefix"] != "INV-" || settings["next_number"] != "1" {
		t.Fatalf("unexpected seeded settings: %#v", settings)
	}

	productRepo := NewProductRepo(db)
	productID, err := productRepo.Create(models.ProductInput{
		Name: "Widget", SKU: "W-1", Type: "sellable", Price: 10, Cost: 4, StockQty: 5, MinStock: 2,
	})
	if err != nil {
		t.Fatalf("Create product: %v", err)
	}
	product, err := productRepo.GetByID(productID)
	if err != nil {
		t.Fatalf("GetByID product: %v", err)
	}
	if product.StockQty != 5 || product.CreatedAt == "" {
		t.Fatalf("unexpected product: %#v", product)
	}

	found, err := productRepo.Search("wid")
	if err != nil || len(found) != 1 {
		t.Fatalf("Search = %#v, %v", found, err)
	}

	product.StockQty = 2
	if err := productRepo.Update(product); err != nil {
		t.Fatalf("Update product: %v", err)
	}
	lowStock, err := productRepo.GetLowStock()
	if err != nil || len(lowStock) != 1 {
		t.Fatalf("GetLowStock = %#v, %v", lowStock, err)
	}

	customerRepo := NewCustomerRepo(db)
	customerID, err := customerRepo.Create(models.CustomerInput{Name: "Jane Doe", Email: "jane@example.com"})
	if err != nil {
		t.Fatalf("Create customer: %v", err)
	}

	invoiceRepo := NewInvoiceRepo(db)
	invoiceID, err := invoiceRepo.Create(models.InvoiceInput{
		CustomerID: &customerID,
		Date:       "2026-12-25",
		Subtotal:   20,
		TaxRate:    10,
		TaxAmount:  2,
		Discount:   1,
		Total:      21,
		Notes:      "Test invoice",
		Items: []models.InvoiceItemInput{{
			ProductID:   &productID,
			ProductName: "Widget",
			Quantity:    2,
			UnitPrice:   10,
			Total:       20,
		}},
	})
	if err != nil {
		t.Fatalf("Create invoice: %v", err)
	}

	invoice, err := invoiceRepo.GetByID(invoiceID)
	if err != nil {
		t.Fatalf("GetByID invoice: %v", err)
	}
	if invoice.InvoiceNo != "INV-1" || invoice.Status != "unpaid" || invoice.CustomerName != "Jane Doe" {
		t.Fatalf("unexpected invoice: %#v", invoice)
	}
	if len(invoice.Items) != 1 || invoice.Items[0].ProductID == nil || *invoice.Items[0].ProductID != productID {
		t.Fatalf("unexpected invoice items: %#v", invoice.Items)
	}

	product, err = productRepo.GetByID(productID)
	if err != nil {
		t.Fatalf("GetByID product after invoice: %v", err)
	}
	if product.StockQty != 0 {
		t.Fatalf("expected stock 0 after invoice, got %d", product.StockQty)
	}

	stats, err := invoiceRepo.GetStats()
	if err != nil {
		t.Fatalf("GetStats: %v", err)
	}
	if stats.Total != 1 || stats.TotalSales != 21 || stats.TotalUnpaid != 21 || stats.TotalPaid != 0 {
		t.Fatalf("unexpected stats: %#v", stats)
	}

	if err := invoiceRepo.UpdateStatus(invoiceID, "paid"); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	if err := invoiceRepo.Delete(invoiceID); err != nil {
		t.Fatalf("Delete invoice: %v", err)
	}
	if _, err := invoiceRepo.GetByID(invoiceID); err == nil {
		t.Fatal("expected error for deleted invoice")
	}
}

func TestServiceAndMixedInvoiceRepositories(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	productRepo := NewProductRepo(db)
	productID, err := productRepo.Create(models.ProductInput{
		Name: "Cable", SKU: "C-1", Type: "sellable", Price: 100, StockQty: 10,
	})
	if err != nil {
		t.Fatalf("Create product: %v", err)
	}

	serviceRepo := NewServiceRepo(db)
	if _, err := serviceRepo.Create(models.ServiceInput{Name: "", Type: "time_based"}); err == nil {
		t.Fatal("expected validation error for empty service name")
	}
	if _, err := serviceRepo.Create(models.ServiceInput{Name: "Bad", Type: "invalid"}); err == nil {
		t.Fatal("expected validation error for invalid service type")
	}

	timeServiceID, err := serviceRepo.Create(models.ServiceInput{
		Name: "Installation", Type: "time_based", HourlyRate: 50, DailyRate: 300, Category: "Field",
	})
	if err != nil {
		t.Fatalf("Create time-based service: %v", err)
	}
	completionServiceID, err := serviceRepo.Create(models.ServiceInput{
		Name: "Tune-up", Type: "completion", CompletionPrice: 250,
	})
	if err != nil {
		t.Fatalf("Create completion service: %v", err)
	}

	allServices, err := serviceRepo.GetAll()
	if err != nil || len(allServices) != 2 {
		t.Fatalf("GetAll services = %#v, %v", allServices, err)
	}
	service, err := serviceRepo.GetByID(timeServiceID)
	if err != nil {
		t.Fatalf("GetByID service: %v", err)
	}
	if service.Type != "time_based" || service.HourlyRate != 50 || service.DailyRate != 300 || service.CreatedAt == "" {
		t.Fatalf("unexpected service: %#v", service)
	}

	found, err := serviceRepo.Search("inst")
	if err != nil || len(found) != 1 || found[0].ID != timeServiceID {
		t.Fatalf("Search services = %#v, %v", found, err)
	}

	service.DailyRate = 350
	if err := serviceRepo.Update(service); err != nil {
		t.Fatalf("Update service: %v", err)
	}
	updated, err := serviceRepo.GetByID(timeServiceID)
	if err != nil || updated.DailyRate != 350 {
		t.Fatalf("GetByID updated service = %#v, %v", updated, err)
	}

	invoiceRepo := NewInvoiceRepo(db)
	invoiceID, err := invoiceRepo.Create(models.InvoiceInput{
		Date:     "2026-12-28",
		Subtotal: 650,
		Total:    650,
		Items: []models.InvoiceItemInput{
			{
				ProductID:   &productID,
				ProductName: "Cable",
				ItemType:    "product",
				Quantity:    2,
				UnitPrice:   100,
				Total:       200,
			},
			{
				ServiceID:    &timeServiceID,
				ServiceName:  "Installation",
				ItemType:     "service",
				Quantity:     1,
				UnitPrice:    350,
				Total:        350,
				RentalPeriod: "Daily",
			},
			{
				ServiceID:   &completionServiceID,
				ServiceName: "Tune-up",
				ItemType:    "service",
				Quantity:    1,
				UnitPrice:   100,
				Total:       100,
			},
		},
	})
	if err != nil {
		t.Fatalf("Create mixed invoice: %v", err)
	}

	invoice, err := invoiceRepo.GetByID(invoiceID)
	if err != nil {
		t.Fatalf("GetByID mixed invoice: %v", err)
	}
	if len(invoice.Items) != 3 {
		t.Fatalf("expected 3 items, got %#v", invoice.Items)
	}
	if invoice.Items[0].ItemType != "product" || invoice.Items[0].ProductID == nil || invoice.Items[0].ProductName != "Cable" {
		t.Fatalf("unexpected product item: %#v", invoice.Items[0])
	}
	if invoice.Items[1].ItemType != "service" || invoice.Items[1].ServiceID == nil || invoice.Items[1].ServiceName != "Installation" || invoice.Items[1].RentalPeriod != "Daily" {
		t.Fatalf("unexpected time-based service item: %#v", invoice.Items[1])
	}
	if invoice.Items[2].ItemType != "service" || invoice.Items[2].ServiceName != "Tune-up" {
		t.Fatalf("unexpected completion service item: %#v", invoice.Items[2])
	}

	product, err := productRepo.GetByID(productID)
	if err != nil {
		t.Fatalf("GetByID product after mixed invoice: %v", err)
	}
	if product.StockQty != 8 {
		t.Fatalf("expected stock 8 after mixed invoice, got %d", product.StockQty)
	}

	if err := serviceRepo.Delete(completionServiceID); err != nil {
		t.Fatalf("Delete service: %v", err)
	}
	if _, err := serviceRepo.GetByID(completionServiceID); err == nil {
		t.Fatal("expected error for deleted service")
	}
}
