import {
  CustomerService,
  DashboardService,
  InvoiceService,
  ProductService,
  ServiceService,
  SettingsService,
} from '../bindings/rocket-invo'
import type {
  Customer,
  DashboardStats,
  Invoice,
  Product,
  ReportData,
  Service,
  Settings,
} from './types'

function list<T>(items: T[] | null | undefined): T[] {
  return items ?? []
}

// Bridge the Go services (via generated Wails bindings) to the window.api
// surface consumed by the React components.
const api: Window['api'] = {
  async getDashboardStats(): Promise<DashboardStats> {
    const stats = await DashboardService.GetDashboardStats()
    return {
      totalProducts: stats.totalProducts,
      totalServices: stats.totalServices,
      totalInvoices: stats.totalInvoices,
      lowStockCount: stats.lowStockCount,
      recentInvoices: list(stats.recentInvoices) as unknown as Invoice[],
      lowStockProducts: list(stats.lowStockProducts) as unknown as Product[],
    }
  },

  async getReport(): Promise<ReportData> {
    return DashboardService.GetReport()
  },

  customers: {
    async getAll(): Promise<Customer[]> {
      return (await CustomerService.GetAll()) ?? []
    },
    async getById(id: number): Promise<Customer> {
      return CustomerService.GetByID(id)
    },
    async create(data): Promise<number> {
      return CustomerService.Create(data)
    },
    async update(data): Promise<void> {
      await CustomerService.Update(data)
    },
    async delete(id: number): Promise<void> {
      await CustomerService.Delete(id)
    },
  },

  products: {
    async getAll(): Promise<Product[]> {
      return list(await ProductService.GetAll()) as unknown as Product[]
    },
    async getById(id: number): Promise<Product> {
      return (await ProductService.GetByID(id)) as unknown as Product
    },
    async create(data): Promise<number> {
      return ProductService.Create(data)
    },
    async update(data): Promise<void> {
      await ProductService.Update(data)
    },
    async delete(id: number): Promise<void> {
      await ProductService.Delete(id)
    },
    async search(query: string): Promise<Product[]> {
      return list(await ProductService.Search(query)) as unknown as Product[]
    },
    async getLowStock(): Promise<Product[]> {
      return list(await ProductService.GetLowStock()) as unknown as Product[]
    },
  },

  services: {
    async getAll(): Promise<Service[]> {
      return list(await ServiceService.GetAll()) as unknown as Service[]
    },
    async getById(id: number): Promise<Service> {
      return (await ServiceService.GetByID(id)) as unknown as Service
    },
    async create(data): Promise<number> {
      return ServiceService.Create(data)
    },
    async update(data): Promise<void> {
      await ServiceService.Update(data)
    },
    async delete(id: number): Promise<void> {
      await ServiceService.Delete(id)
    },
    async search(query: string): Promise<Service[]> {
      return list(await ServiceService.Search(query)) as unknown as Service[]
    },
  },

  invoices: {
    async getAll(): Promise<Invoice[]> {
      return list(await InvoiceService.GetAll()) as unknown as Invoice[]
    },
    async getById(id: number): Promise<Invoice> {
      return (await InvoiceService.GetByID(id)) as unknown as Invoice
    },
    async create(data): Promise<number> {
      return InvoiceService.Create(data)
    },
    async updateStatus(id: number, status: string): Promise<void> {
      await InvoiceService.UpdateStatus(id, status)
    },
    async delete(id: number): Promise<void> {
      await InvoiceService.Delete(id)
    },
  },

  settings: {
    async getAll(): Promise<Settings> {
      const data = await SettingsService.GetAll()
      return Object.fromEntries(
        Object.entries(data ?? {}).filter((entry): entry is [string, string] => entry[1] !== undefined),
      ) as unknown as Settings
    },
    async set(key: string, value: string): Promise<void> {
      await SettingsService.Set(key, value)
    },
  },
}

window.api = api

export default api
