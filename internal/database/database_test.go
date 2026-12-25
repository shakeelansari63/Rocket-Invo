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
