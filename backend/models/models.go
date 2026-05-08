package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SkillLevel string

const (
	SkillLevelJunior   SkillLevel = "junior"
	SkillLevelIntermediate SkillLevel = "intermediate"
	SkillLevelSenior   SkillLevel = "senior"
	SkillLevelMaster   SkillLevel = "master"
)

type ServiceCategory string

const (
	ServiceCategoryWashCutBlow ServiceCategory = "wash_cut_blow"
	ServiceCategoryPermDye     ServiceCategory = "perm_dye"
	ServiceCategoryTreatment   ServiceCategory = "treatment"
)

type AppointmentStatus string

const (
	AppointmentStatusPending   AppointmentStatus = "pending"
	AppointmentStatusConfirmed AppointmentStatus = "confirmed"
	AppointmentStatusCompleted AppointmentStatus = "completed"
	AppointmentStatusCancelled AppointmentStatus = "cancelled"
	AppointmentStatusNoShow    AppointmentStatus = "no_show"
)

type MembershipStatus string

const (
	MembershipStatusActive   MembershipStatus = "active"
	MembershipStatusInactive MembershipStatus = "inactive"
	MembershipStatusSuspended MembershipStatus = "suspended"
)

type TransactionType string

const (
	TransactionTypeRecharge  TransactionType = "recharge"
	TransactionTypeConsume   TransactionType = "consume"
	TransactionTypeRefund    TransactionType = "refund"
)

type DayOfWeek string

const (
	DayMonday    DayOfWeek = "monday"
	DayTuesday   DayOfWeek = "tuesday"
	DayWednesday DayOfWeek = "wednesday"
	DayThursday  DayOfWeek = "thursday"
	DayFriday    DayOfWeek = "friday"
	DaySaturday  DayOfWeek = "saturday"
	DaySunday    DayOfWeek = "sunday"
)

type Stylist struct {
	ID            uuid.UUID      `json:"id" gorm:"primaryKey"`
	Name          string         `json:"name" gorm:"type:varchar(100);not null"`
	Phone         string         `json:"phone" gorm:"type:varchar(20);uniqueIndex"`
	Email         string         `json:"email" gorm:"type:varchar(100)"`
	SkillLevel    SkillLevel     `json:"skillLevel" gorm:"type:varchar(20);not null;default:'junior'"`
	Description   string         `json:"description" gorm:"type:text"`
	AvatarURL     string         `json:"avatarUrl" gorm:"type:varchar(255)"`
	IsActive      bool           `json:"isActive" gorm:"default:true"`
	MaxDailyHours int            `json:"maxDailyHours" gorm:"default:8"`
	MaxWeeklyHours int           `json:"maxWeeklyHours" gorm:"default:40"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`

	Skills        []Skill        `json:"skills,omitempty" gorm:"many2many:stylist_skills;"`
	Schedules     []Schedule     `json:"schedules,omitempty" gorm:"foreignKey:StylistID"`
	PortfolioItems []PortfolioItem `json:"portfolioItems,omitempty" gorm:"foreignKey:StylistID"`
	Appointments  []Appointment  `json:"appointments,omitempty" gorm:"foreignKey:StylistID"`
}

type Skill struct {
	ID          uuid.UUID      `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"type:varchar(100);not null;uniqueIndex"`
	Description string         `json:"description" gorm:"type:text"`
	Category    ServiceCategory `json:"category" gorm:"type:varchar(50)"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	Stylists []Stylist `json:"stylists,omitempty" gorm:"many2many:stylist_skills;"`
}

type PortfolioItem struct {
	ID          uuid.UUID      `json:"id" gorm:"primaryKey"`
	StylistID   uuid.UUID      `json:"stylistId" gorm:"not null;index"`
	Title       string         `json:"title" gorm:"type:varchar(200);not null"`
	Description string         `json:"description" gorm:"type:text"`
	ImageURL    string         `json:"imageUrl" gorm:"type:varchar(255);not null"`
	Tags        string         `json:"tags" gorm:"type:varchar(500)"`
	SortOrder   int            `json:"sortOrder" gorm:"default:0"`
	IsFeatured  bool           `json:"isFeatured" gorm:"default:false"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type Schedule struct {
	ID           uuid.UUID  `json:"id" gorm:"primaryKey"`
	StylistID    uuid.UUID  `json:"stylistId" gorm:"not null;index"`
	DayOfWeek    DayOfWeek  `json:"dayOfWeek" gorm:"type:varchar(20);not null"`
	StartTime    string     `json:"startTime" gorm:"type:varchar(5);not null"`
	EndTime      string     `json:"endTime" gorm:"type:varchar(5);not null"`
	IsWorkingDay bool       `json:"isWorkingDay" gorm:"column:is_working_day;default:true"`
	CreatedAt    *time.Time `json:"createdAt,omitempty" gorm:"-"`
	UpdatedAt    *time.Time `json:"updatedAt,omitempty" gorm:"-"`
}

type Service struct {
	ID           uuid.UUID       `json:"id" gorm:"primaryKey"`
	Name         string          `json:"name" gorm:"type:varchar(100);not null"`
	Category     ServiceCategory `json:"category" gorm:"type:varchar(50);not null;index"`
	Description  string          `json:"description" gorm:"type:text"`
	Price        float64         `json:"price" gorm:"type:decimal(10,2);not null"`
	Duration     int             `json:"duration" gorm:"not null"`
	IsActive     bool            `json:"isActive" gorm:"default:true"`
	SortOrder    int             `json:"sortOrder" gorm:"default:0"`
	CreatedAt    time.Time       `json:"createdAt"`
	UpdatedAt    time.Time       `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt  `json:"-" gorm:"index"`

	Appointments []Appointment   `json:"appointments,omitempty" gorm:"foreignKey:ServiceID"`
}

type Customer struct {
	ID            uuid.UUID      `json:"id" gorm:"primaryKey"`
	Name          string         `json:"name" gorm:"type:varchar(100);not null"`
	Phone         string         `json:"phone" gorm:"type:varchar(20);uniqueIndex;not null"`
	Email         string         `json:"email" gorm:"type:varchar(100)"`
	Gender        string         `json:"gender" gorm:"type:varchar(10)"`
	Birthday      *time.Time     `json:"birthday"`
	Notes         string         `json:"notes" gorm:"type:text"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`

	Appointments    []Appointment        `json:"appointments,omitempty" gorm:"foreignKey:CustomerID"`
	MembershipCards []MembershipCard     `json:"membershipCards,omitempty" gorm:"foreignKey:CustomerID"`
}

type Appointment struct {
	ID             uuid.UUID         `json:"id" gorm:"primaryKey"`
	CustomerID     uuid.UUID         `json:"customerId" gorm:"not null;index"`
	StylistID      uuid.UUID         `json:"stylistId" gorm:"not null;index"`
	ServiceID      uuid.UUID         `json:"serviceId" gorm:"not null;index"`
	AppointmentDate time.Time        `json:"appointmentDate" gorm:"not null;index"`
	StartTime      string            `json:"startTime" gorm:"type:varchar(5);not null"`
	EndTime        string            `json:"endTime" gorm:"type:varchar(5);not null"`
	Status         AppointmentStatus `json:"status" gorm:"type:varchar(20);not null;default:'pending'"`
	Notes          string            `json:"notes" gorm:"type:text"`
	TotalPrice     float64           `json:"totalPrice" gorm:"type:decimal(10,2)"`
	UsedMembership bool              `json:"usedMembership" gorm:"default:false"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt    `json:"-" gorm:"index"`

	Customer *Customer `json:"customer,omitempty" gorm:"foreignKey:CustomerID"`
	Stylist  *Stylist  `json:"stylist,omitempty" gorm:"foreignKey:StylistID"`
	Service  *Service  `json:"service,omitempty" gorm:"foreignKey:ServiceID"`
}

type MembershipCard struct {
	ID             uuid.UUID        `json:"id" gorm:"primaryKey"`
	CustomerID     uuid.UUID        `json:"customerId" gorm:"not null;index"`
	CardNumber     string           `json:"cardNumber" gorm:"type:varchar(50);uniqueIndex;not null"`
	CardType       string           `json:"cardType" gorm:"type:varchar(50);not null"`
	Balance        float64          `json:"balance" gorm:"type:decimal(10,2);not null;default:0"`
	TotalRecharge  float64          `json:"totalRecharge" gorm:"type:decimal(10,2);not null;default:0"`
	TotalConsume   float64          `json:"totalConsume" gorm:"type:decimal(10,2);not null;default:0"`
	Status         MembershipStatus `json:"status" gorm:"type:varchar(20);not null;default:'active'"`
	DiscountRate   float64          `json:"discountRate" gorm:"type:decimal(3,2);default:1.0"`
	ExpiryDate     *time.Time       `json:"expiryDate"`
	CreatedAt      time.Time        `json:"createdAt"`
	UpdatedAt      time.Time        `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt   `json:"-" gorm:"index"`

	Customer *Customer           `json:"customer,omitempty" gorm:"foreignKey:CustomerID"`
	Transactions []MembershipTransaction `json:"transactions,omitempty" gorm:"foreignKey:CardID"`
}

type MembershipTransaction struct {
	ID             uuid.UUID       `json:"id" gorm:"primaryKey"`
	CardID         uuid.UUID       `json:"cardId" gorm:"not null;index"`
	TransactionType TransactionType `json:"transactionType" gorm:"type:varchar(20);not null"`
	Amount         float64         `json:"amount" gorm:"type:decimal(10,2);not null"`
	BalanceBefore  float64         `json:"balanceBefore" gorm:"type:decimal(10,2);not null"`
	BalanceAfter   float64         `json:"balanceAfter" gorm:"type:decimal(10,2);not null"`
	Description    string          `json:"description" gorm:"type:text"`
	AppointmentID  *uuid.UUID      `json:"appointmentId"`
	CreatedAt      time.Time       `json:"createdAt"`

	Card *MembershipCard `json:"card,omitempty" gorm:"foreignKey:CardID"`
}

type Product struct {
	ID          uuid.UUID      `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"type:varchar(200);not null"`
	Category    string         `json:"category" gorm:"type:varchar(100);index"`
	Brand       string         `json:"brand" gorm:"type:varchar(100)"`
	Description string         `json:"description" gorm:"type:text"`
	SKU         string         `json:"sku" gorm:"type:varchar(50);uniqueIndex"`
	Barcode     string         `json:"barcode" gorm:"type:varchar(50)"`
	CostPrice   float64        `json:"costPrice" gorm:"type:decimal(10,2);not null"`
	SellPrice   float64        `json:"sellPrice" gorm:"type:decimal(10,2);not null"`
	Stock       int            `json:"stock" gorm:"not null;default:0"`
	MinStock    int            `json:"minStock" gorm:"default:10"`
	MaxStock    int            `json:"maxStock" gorm:"default:100"`
	ImageURL    string         `json:"imageUrl" gorm:"type:varchar(255)"`
	IsActive    bool           `json:"isActive" gorm:"default:true"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	OrderItems []SalesOrderItem `json:"orderItems,omitempty" gorm:"foreignKey:ProductID"`
}

type SalesOrder struct {
	ID           uuid.UUID  `json:"id" gorm:"primaryKey"`
	OrderNumber  string     `json:"orderNumber" gorm:"type:varchar(50);uniqueIndex;not null"`
	CustomerID   *uuid.UUID `json:"customerId" gorm:"index"`
	StylistID    *uuid.UUID `json:"stylistId" gorm:"index"`
	TotalAmount  float64    `json:"totalAmount" gorm:"type:decimal(10,2);not null"`
	Discount     float64    `json:"discount" gorm:"type:decimal(10,2);default:0"`
	FinalAmount  float64    `json:"finalAmount" gorm:"type:decimal(10,2);not null"`
	PaymentMethod string    `json:"paymentMethod" gorm:"type:varchar(50)"`
	Notes        string     `json:"notes" gorm:"type:text"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`

	Items []SalesOrderItem `json:"items,omitempty" gorm:"foreignKey:OrderID"`
}

type SalesOrderItem struct {
	ID        uuid.UUID `json:"id" gorm:"primaryKey"`
	OrderID   uuid.UUID `json:"orderId" gorm:"not null;index"`
	ProductID uuid.UUID `json:"productId" gorm:"not null;index"`
	Quantity  int       `json:"quantity" gorm:"not null"`
	UnitPrice float64   `json:"unitPrice" gorm:"type:decimal(10,2);not null"`
	Subtotal  float64   `json:"subtotal" gorm:"type:decimal(10,2);not null"`

	Order   *SalesOrder `json:"order,omitempty" gorm:"foreignKey:OrderID"`
	Product *Product    `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (s *Stylist) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (s *Skill) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (p *PortfolioItem) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (s *Schedule) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (s *Service) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (c *Customer) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func (a *Appointment) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func (m *MembershipCard) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

func (m *MembershipTransaction) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (s *SalesOrder) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (s *SalesOrderItem) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}
