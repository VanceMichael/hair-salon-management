export type SkillLevel = 'junior' | 'intermediate' | 'senior' | 'master'

export type ServiceCategory = 'wash_cut_blow' | 'perm_dye' | 'treatment'

export type AppointmentStatus = 'pending' | 'confirmed' | 'completed' | 'cancelled' | 'no_show'

export type MembershipStatus = 'active' | 'inactive' | 'suspended'

export type TransactionType = 'recharge' | 'consume' | 'refund'

export type DayOfWeek = 'monday' | 'tuesday' | 'wednesday' | 'thursday' | 'friday' | 'saturday' | 'sunday'

export interface Skill {
  id: string
  name: string
  description: string
  category: ServiceCategory
  createdAt: string
  updatedAt: string
}

export interface Stylist {
  id: string
  name: string
  phone: string
  email: string
  skillLevel: SkillLevel
  description: string
  avatarUrl: string
  isActive: boolean
  maxDailyHours: number
  maxWeeklyHours: number
  createdAt: string
  updatedAt: string
  skills?: Skill[]
  schedules?: Schedule[]
  portfolioItems?: PortfolioItem[]
}

export interface PortfolioItem {
  id: string
  stylistId: string
  title: string
  description: string
  imageUrl: string
  tags: string
  sortOrder: number
  isFeatured: boolean
  createdAt: string
  updatedAt: string
}

export interface Schedule {
  id?: string
  stylistId: string
  dayOfWeek: DayOfWeek
  startTime: string
  endTime: string
  isWorkingDay: boolean
  createdAt: string
  updatedAt: string
}

export interface Service {
  id: string
  name: string
  category: ServiceCategory
  description: string
  price: number
  duration: number
  isActive: boolean
  sortOrder: number
  createdAt: string
  updatedAt: string
}

export interface Customer {
  id: string
  name: string
  phone: string
  email: string
  gender: string
  birthday?: string
  notes: string
  createdAt: string
  updatedAt: string
  membershipCards?: MembershipCard[]
}

export interface Appointment {
  id: string
  customerId: string
  stylistId: string
  serviceId: string
  appointmentDate: string
  startTime: string
  endTime: string
  status: AppointmentStatus
  notes: string
  totalPrice: number
  usedMembership: boolean
  createdAt: string
  updatedAt: string
  customer?: Customer
  stylist?: Stylist
  service?: Service
}

export interface MembershipCard {
  id: string
  customerId: string
  cardNumber: string
  cardType: string
  balance: number
  totalRecharge: number
  totalConsume: number
  status: MembershipStatus
  discountRate: number
  expiryDate?: string
  createdAt: string
  updatedAt: string
  customer?: Customer
  transactions?: MembershipTransaction[]
}

export interface MembershipTransaction {
  id: string
  cardId: string
  transactionType: TransactionType
  amount: number
  balanceBefore: number
  balanceAfter: number
  description: string
  appointmentId?: string
  createdAt: string
  card?: MembershipCard
}

export interface Product {
  id: string
  name: string
  category: string
  brand: string
  description: string
  sku: string
  barcode: string
  costPrice: number
  sellPrice: number
  stock: number
  minStock: number
  maxStock: number
  imageUrl: string
  isActive: boolean
  createdAt: string
  updatedAt: string
}

export interface SalesOrderItem {
  id: string
  orderId: string
  productId: string
  quantity: number
  unitPrice: number
  subtotal: number
  product?: Product
}

export interface SalesOrder {
  id: string
  orderNumber: string
  customerId?: string
  stylistId?: string
  totalAmount: number
  discount: number
  finalAmount: number
  paymentMethod: string
  notes: string
  createdAt: string
  updatedAt: string
  items?: SalesOrderItem[]
}

export interface StylistStatistics {
  stylistId: string
  stylistName: string
  totalAppointments: number
  completedAppointments: number
  totalRevenue: number
  averageRevenue: number
  productSales: number
  totalRevenueWithProducts: number
}

export interface ServiceStatistics {
  serviceId: string
  serviceName: string
  category: string
  totalBookings: number
  totalRevenue: number
  averagePrice: number
}

export interface DailyStatistics {
  date: string
  totalAppointments: number
  completedAppointments: number
  totalRevenue: number
  productSales: number
  newCustomers: number
  membershipRecharge: number
}

export interface OverviewStatistics {
  totalAppointments: number
  completedAppointments: number
  serviceRevenue: number
  productSales: number
  membershipRecharge: number
  newCustomers: number
  activeStylists: number
  activeMembers: number
  totalRevenue: number
}
