import axios from 'axios'
import type {
  Stylist, Service, Appointment, Customer, MembershipCard,
  Product, SalesOrder, Skill, StylistStatistics, ServiceStatistics,
  DailyStatistics, OverviewStatistics, MembershipTransaction
} from '../types'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

export const healthCheck = async () => {
  const response = await axios.get('/health')
  return response.data
}

export const stylistApi = {
  getAll: (activeOnly = true) =>
    api.get<Stylist[]>(`/stylists?active=${activeOnly}`),
  
  getById: (id: string) =>
    api.get<Stylist>(`/stylists/${id}`),
  
  create: (data: Partial<Stylist>) =>
    api.post<Stylist>('/stylists', data),
  
  update: (id: string, data: Partial<Stylist>) =>
    api.put<Stylist>(`/stylists/${id}`, data),
  
  delete: (id: string) =>
    api.delete(`/stylists/${id}`),
  
  addSkill: (stylistId: string, skillId: string) =>
    api.post(`/stylists/${stylistId}/skills`, { skillId }),
  
  removeSkill: (stylistId: string, skillId: string) =>
    api.delete(`/stylists/${stylistId}/skills/${skillId}`),
  
  setSchedule: (stylistId: string, schedules: any[]) =>
    api.put(`/stylists/${stylistId}/schedule`, schedules),
  
  getAvailableSlots: (stylistId: string, date: string, duration: number) =>
    api.get<{ stylistId: string; date: string; slots: string[] }>(
      `/stylists/${stylistId}/available-slots?date=${date}&duration=${duration}`
    ),
  
  addPortfolioItem: (stylistId: string, data: any) =>
    api.post(`/stylists/${stylistId}/portfolio`, data),
  
  getPortfolio: (stylistId: string) =>
    api.get(`/stylists/${stylistId}/portfolio`),
  
  deletePortfolioItem: (stylistId: string, itemId: string) =>
    api.delete(`/stylists/${stylistId}/portfolio/${itemId}`),
}

export const serviceApi = {
  getAll: (activeOnly = true) =>
    api.get<Service[]>(`/services?active=${activeOnly}`),
  
  getById: (id: string) =>
    api.get<Service>(`/services/${id}`),
  
  getByCategory: (category: string) =>
    api.get<Service[]>(`/services/category/${category}`),
  
  create: (data: Partial<Service>) =>
    api.post<Service>('/services', data),
  
  update: (id: string, data: Partial<Service>) =>
    api.put<Service>(`/services/${id}`, data),
  
  delete: (id: string) =>
    api.delete(`/services/${id}`),
}

export const appointmentApi = {
  getAllByDate: (date: string) =>
    api.get<Appointment[]>(`/appointments?date=${date}`),
  
  getById: (id: string) =>
    api.get<Appointment>(`/appointments/${id}`),
  
  getByStylist: (stylistId: string, startDate?: string, endDate?: string) => {
    let url = `/appointments/stylist/${stylistId}`
    if (startDate) url += `?startDate=${startDate}`
    if (endDate) url += `&endDate=${endDate}`
    return api.get<Appointment[]>(url)
  },
  
  getByCustomer: (customerId: string) =>
    api.get<Appointment[]>(`/appointments/customer/${customerId}`),
  
  getAvailableStylists: (serviceId: string, date: string, startTime: string) =>
    api.get<Stylist[]>(
      `/appointments/available-stylists?serviceId=${serviceId}&date=${date}&startTime=${startTime}`
    ),
  
  create: (data: Partial<Appointment>) =>
    api.post<Appointment>('/appointments', data),
  
  update: (id: string, data: Partial<Appointment>) =>
    api.put<Appointment>(`/appointments/${id}`, data),
  
  updateStatus: (id: string, status: string, useMembership = false, cardId?: string) =>
    api.put(`/appointments/${id}/status`, { status, useMembership, cardId }),
  
  delete: (id: string) =>
    api.delete(`/appointments/${id}`),
}

export const customerApi = {
  getAll: () =>
    api.get<Customer[]>('/customers'),
  
  getById: (id: string) =>
    api.get<Customer>(`/customers/${id}`),
  
  getByPhone: (phone: string) =>
    api.get<Customer>(`/customers/phone/${phone}`),
  
  search: (keyword: string) =>
    api.get<Customer[]>(`/customers/search?keyword=${keyword}`),
  
  create: (data: Partial<Customer>) =>
    api.post<Customer>('/customers', data),
  
  update: (id: string, data: Partial<Customer>) =>
    api.put<Customer>(`/customers/${id}`, data),
  
  delete: (id: string) =>
    api.delete(`/customers/${id}`),
}

export const membershipApi = {
  getAll: () =>
    api.get<MembershipCard[]>('/memberships'),
  
  getById: (id: string) =>
    api.get<MembershipCard>(`/memberships/${id}`),
  
  getByCardNumber: (cardNumber: string) =>
    api.get<MembershipCard>(`/memberships/card/${cardNumber}`),
  
  getByCustomer: (customerId: string) =>
    api.get<MembershipCard[]>(`/memberships/customer/${customerId}`),
  
  create: (data: Partial<MembershipCard>) =>
    api.post<MembershipCard>('/memberships', data),
  
  recharge: (id: string, amount: number, description: string) =>
    api.post(`/memberships/${id}/recharge`, { amount, description }),
  
  consume: (id: string, amount: number, description: string, appointmentId?: string) =>
    api.post(`/memberships/${id}/consume`, { amount, description, appointmentId }),
  
  refund: (id: string, amount: number, description: string) =>
    api.post(`/memberships/${id}/refund`, { amount, description }),
  
  updateStatus: (id: string, status: string) =>
    api.put(`/memberships/${id}/status`, { status }),
  
  getTransactions: (id: string, limit = 0) =>
    api.get<MembershipTransaction[]>(`/memberships/${id}/transactions?limit=${limit}`),
}

export const productApi = {
  getAll: (activeOnly = true) =>
    api.get<Product[]>(`/products?active=${activeOnly}`),
  
  getById: (id: string) =>
    api.get<Product>(`/products/${id}`),
  
  getBySKU: (sku: string) =>
    api.get<Product>(`/products/sku/${sku}`),
  
  getByCategory: (category: string) =>
    api.get<Product[]>(`/products/category/${category}`),
  
  getLowStock: () =>
    api.get<Product[]>('/products/low-stock'),
  
  create: (data: Partial<Product>) =>
    api.post<Product>('/products', data),
  
  update: (id: string, data: Partial<Product>) =>
    api.put<Product>(`/products/${id}`, data),
  
  updateStock: (id: string, quantity: number) =>
    api.put(`/products/${id}/stock`, { quantity }),
  
  delete: (id: string) =>
    api.delete(`/products/${id}`),
}

export const salesApi = {
  getAll: (startDate?: string, endDate?: string) => {
    let url = '/sales'
    if (startDate) url += `?startDate=${startDate}`
    if (endDate) url += `&endDate=${endDate}`
    return api.get<SalesOrder[]>(url)
  },
  
  getById: (id: string) =>
    api.get<SalesOrder>(`/sales/${id}`),
  
  getByStylist: (stylistId: string, startDate?: string, endDate?: string) => {
    let url = `/sales/stylist/${stylistId}`
    if (startDate) url += `?startDate=${startDate}`
    if (endDate) url += `&endDate=${endDate}`
    return api.get<SalesOrder[]>(url)
  },
  
  create: (data: Partial<SalesOrder>) =>
    api.post<SalesOrder>('/sales', data),
}

export const skillApi = {
  getAll: () =>
    api.get<Skill[]>('/skills'),
  
  getById: (id: string) =>
    api.get<Skill>(`/skills/${id}`),
  
  getByCategory: (category: string) =>
    api.get<Skill[]>(`/skills/category/${category}`),
  
  create: (data: Partial<Skill>) =>
    api.post<Skill>('/skills', data),
  
  update: (id: string, data: Partial<Skill>) =>
    api.put<Skill>(`/skills/${id}`, data),
  
  delete: (id: string) =>
    api.delete(`/skills/${id}`),
}

export const statisticsApi = {
  getOverview: (startDate?: string, endDate?: string) => {
    let url = '/statistics/overview'
    if (startDate) url += `?startDate=${startDate}`
    if (endDate) url += `&endDate=${endDate}`
    return api.get<OverviewStatistics>(url)
  },
  
  getStylistStats: (stylistId: string, startDate?: string, endDate?: string) => {
    let url = `/statistics/stylists/${stylistId}`
    if (startDate) url += `?startDate=${startDate}`
    if (endDate) url += `&endDate=${endDate}`
    return api.get<StylistStatistics>(url)
  },
  
  getAllStylistStats: (startDate?: string, endDate?: string) => {
    let url = '/statistics/stylists'
    if (startDate) url += `?startDate=${startDate}`
    if (endDate) url += `&endDate=${endDate}`
    return api.get<StylistStatistics[]>(url)
  },
  
  getServiceStats: (startDate?: string, endDate?: string) => {
    let url = '/statistics/services'
    if (startDate) url += `?startDate=${startDate}`
    if (endDate) url += `&endDate=${endDate}`
    return api.get<ServiceStatistics[]>(url)
  },
  
  getDailyStats: (startDate?: string, endDate?: string) => {
    let url = '/statistics/daily'
    if (startDate) url += `?startDate=${startDate}`
    if (endDate) url += `&endDate=${endDate}`
    return api.get<DailyStatistics[]>(url)
  },
}

export default api
