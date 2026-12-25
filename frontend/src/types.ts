import type {
  Customer as CustomerModel,
  CustomerInput as CustomerInputModel,
  Invoice as InvoiceModel,
  InvoiceInput as InvoiceInputModel,
  InvoiceItem as InvoiceItemModel,
  InvoiceItemInput as InvoiceItemInputModel,
  Product as ProductModel,
  ProductInput as ProductInputModel,
  ReportData as ReportDataModel,
} from '../bindings/rocket-invo/internal/models'

export type InvoiceStatus = 'unpaid' | 'paid' | 'cancelled'

export type Product = Omit<ProductModel, 'type'> & {
  type: 'sellable' | 'rentable'
}

export type Customer = CustomerModel
export type CustomerInput = CustomerInputModel

export type InvoiceItem = InvoiceItemModel
export type InvoiceItemInput = InvoiceItemInputModel

export type Invoice = Omit<InvoiceModel, 'status' | 'items'> & {
  status: InvoiceStatus
  items: InvoiceItem[]
}

export type InvoiceInput = InvoiceInputModel

export type ProductInput = ProductInputModel

export interface DashboardStats {
  totalProducts: number
  totalInvoices: number
  lowStockCount: number
  recentInvoices: Invoice[]
  lowStockProducts: Product[]
}

export type ReportData = ReportDataModel

export interface Settings {
  business_name: string
  business_address: string
  business_phone: string
  business_email: string
  tax_rate: string
  currency: string
  invoice_prefix: string
  next_number: string
}

declare global {
  interface Window {
    api: {
      getDashboardStats: () => Promise<DashboardStats>
      getReport: () => Promise<ReportData>
      customers: {
        getAll: () => Promise<Customer[]>
        getById: (id: number) => Promise<Customer>
        create: (data: CustomerInput) => Promise<number>
        update: (data: Customer) => Promise<void>
        delete: (id: number) => Promise<void>
      }
      products: {
        getAll: () => Promise<Product[]>
        getById: (id: number) => Promise<Product>
        create: (data: ProductInput) => Promise<number>
        update: (data: Product) => Promise<void>
        delete: (id: number) => Promise<void>
        search: (query: string) => Promise<Product[]>
        getLowStock: () => Promise<Product[]>
      }
      invoices: {
        getAll: () => Promise<Invoice[]>
        getById: (id: number) => Promise<Invoice>
        create: (data: InvoiceInput) => Promise<number>
        updateStatus: (id: number, status: string) => Promise<void>
        delete: (id: number) => Promise<void>
      }
      settings: {
        getAll: () => Promise<Settings>
        set: (key: string, value: string) => Promise<void>
      }
    }
  }
}
