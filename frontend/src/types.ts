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
  Service as ServiceModel,
  ServiceInput as ServiceInputModel,
} from '../bindings/rocket-invo/internal/models'

export type InvoiceStatus = 'unpaid' | 'paid' | 'cancelled'

export type Product = Omit<ProductModel, 'type'> & {
  type: 'sellable' | 'rentable'
}

export type Customer = CustomerModel
export type CustomerInput = CustomerInputModel

export type ServiceType = 'time_based' | 'completion'

export type Service = Omit<ServiceModel, 'type'> & {
  type: ServiceType
}

export type ServiceInput = ServiceInputModel

export type InvoiceItemType = 'product' | 'service'

export type InvoiceItem = Omit<InvoiceItemModel, 'item_type'> & {
  item_type: InvoiceItemType
}
export type InvoiceItemInput = InvoiceItemInputModel

export type Invoice = Omit<InvoiceModel, 'status' | 'items'> & {
  status: InvoiceStatus
  items: InvoiceItem[]
}

export type InvoiceInput = InvoiceInputModel

export type ProductInput = ProductInputModel

export interface DashboardStats {
  totalProducts: number
  totalServices: number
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
      services: {
        getAll: () => Promise<Service[]>
        getById: (id: number) => Promise<Service>
        create: (data: ServiceInput) => Promise<number>
        update: (data: Service) => Promise<void>
        delete: (id: number) => Promise<void>
        search: (query: string) => Promise<Service[]>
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
