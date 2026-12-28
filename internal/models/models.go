package models

type Product struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	SKU           string  `json:"sku"`
	Description   string  `json:"description"`
	Type          string  `json:"type"`
	Price         float64 `json:"price"`
	Cost          float64 `json:"cost"`
	RentalHourly  float64 `json:"rental_hourly"`
	RentalDaily   float64 `json:"rental_daily"`
	RentalMonthly float64 `json:"rental_monthly"`
	StockQty      int     `json:"stock_qty"`
	MinStock      int     `json:"min_stock"`
	Category      string  `json:"category"`
	Supplier      string  `json:"supplier"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type ProductInput struct {
	Name          string  `json:"name"`
	SKU           string  `json:"sku"`
	Description   string  `json:"description"`
	Type          string  `json:"type"`
	Price         float64 `json:"price"`
	Cost          float64 `json:"cost"`
	RentalHourly  float64 `json:"rental_hourly"`
	RentalDaily   float64 `json:"rental_daily"`
	RentalMonthly float64 `json:"rental_monthly"`
	StockQty      int     `json:"stock_qty"`
	MinStock      int     `json:"min_stock"`
	Category      string  `json:"category"`
	Supplier      string  `json:"supplier"`
}

type Service struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Type            string  `json:"type"`
	HourlyRate      float64 `json:"hourly_rate"`
	DailyRate       float64 `json:"daily_rate"`
	CompletionPrice float64 `json:"completion_price"`
	Category        string  `json:"category"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type ServiceInput struct {
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Type            string  `json:"type"`
	HourlyRate      float64 `json:"hourly_rate"`
	DailyRate       float64 `json:"daily_rate"`
	CompletionPrice float64 `json:"completion_price"`
	Category        string  `json:"category"`
}

type Customer struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Address   string `json:"address"`
	CreatedAt string `json:"created_at"`
}

type CustomerInput struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
}

type InvoiceItem struct {
	ID           int64   `json:"id"`
	InvoiceID    int64   `json:"invoice_id"`
	ProductID    *int64  `json:"product_id"`
	ProductName  string  `json:"product_name"`
	ServiceID    *int64  `json:"service_id"`
	ServiceName  string  `json:"service_name"`
	ItemType     string  `json:"item_type"`
	Quantity     int     `json:"quantity"`
	UnitPrice    float64 `json:"unit_price"`
	Total        float64 `json:"total"`
	RentalPeriod string  `json:"rental_period"`
}

type InvoiceItemInput struct {
	ProductID    *int64  `json:"product_id"`
	ProductName  string  `json:"product_name"`
	ServiceID    *int64  `json:"service_id"`
	ServiceName  string  `json:"service_name"`
	ItemType     string  `json:"item_type"`
	Quantity     int     `json:"quantity"`
	UnitPrice    float64 `json:"unit_price"`
	Total        float64 `json:"total"`
	RentalPeriod string  `json:"rental_period"`
}

type Invoice struct {
	ID           int64         `json:"id"`
	InvoiceNo    string        `json:"invoice_no"`
	CustomerID   *int64        `json:"customer_id"`
	CustomerName string        `json:"customer_name"`
	Date         string        `json:"date"`
	Subtotal     float64       `json:"subtotal"`
	TaxRate      float64       `json:"tax_rate"`
	TaxAmount    float64       `json:"tax_amount"`
	Discount     float64       `json:"discount"`
	Total        float64       `json:"total"`
	Notes        string        `json:"notes"`
	Status       string        `json:"status"`
	CreatedAt    string        `json:"created_at"`
	Items        []InvoiceItem `json:"items"`
}

type InvoiceInput struct {
	CustomerID *int64             `json:"customer_id"`
	Date       string             `json:"date"`
	Subtotal   float64            `json:"subtotal"`
	TaxRate    float64            `json:"tax_rate"`
	TaxAmount  float64            `json:"tax_amount"`
	Discount   float64            `json:"discount"`
	Total      float64            `json:"total"`
	Notes      string             `json:"notes"`
	Items      []InvoiceItemInput `json:"items"`
}

type DashboardStats struct {
	TotalProducts    int       `json:"totalProducts"`
	TotalServices    int       `json:"totalServices"`
	TotalInvoices    int       `json:"totalInvoices"`
	LowStockCount    int       `json:"lowStockCount"`
	RecentInvoices   []Invoice `json:"recentInvoices"`
	LowStockProducts []Product `json:"lowStockProducts"`
}

type SalesSummary struct {
	TotalInvoices int     `json:"totalInvoices"`
	TotalSales    float64 `json:"totalSales"`
	TotalPaid     float64 `json:"totalPaid"`
	TotalUnpaid   float64 `json:"totalUnpaid"`
}

type InventorySummary struct {
	TotalProducts   int     `json:"totalProducts"`
	TotalStockUnits int     `json:"totalStockUnits"`
	InventoryValue  float64 `json:"inventoryValue"`
}

type ReportData struct {
	SalesSummary     SalesSummary     `json:"salesSummary"`
	InventorySummary InventorySummary `json:"inventorySummary"`
}
