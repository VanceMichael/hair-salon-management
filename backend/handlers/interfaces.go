package handlers

import (
	"hair-salon-management/models"
	"time"

	"github.com/google/uuid"
)

type AppointmentService interface {
	Create(appointment *models.Appointment) error
	GetByID(id uuid.UUID) (*models.Appointment, error)
	GetByDate(date time.Time) ([]models.Appointment, error)
	GetByStylist(stylistID uuid.UUID, startDate, endDate time.Time) ([]models.Appointment, error)
	GetByCustomer(customerID uuid.UUID) ([]models.Appointment, error)
	UpdateStatus(id uuid.UUID, status models.AppointmentStatus, useMembership bool, cardID *uuid.UUID) error
	Update(appointment *models.Appointment) error
	Delete(id uuid.UUID) error
	GetAvailableStylists(serviceID uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error)
	GetAllAvailableSlots(date time.Time, serviceID uuid.UUID) (map[uuid.UUID][]string, error)
}

type StylistService interface {
	Create(stylist *models.Stylist) error
	GetByID(id uuid.UUID) (*models.Stylist, error)
	GetAll(activeOnly bool) ([]models.Stylist, error)
	UpdatePartial(id uuid.UUID, updates map[string]interface{}) error
	Delete(id uuid.UUID) error
	AddSkill(stylistID uuid.UUID, skillID uuid.UUID) error
	RemoveSkill(stylistID uuid.UUID, skillID uuid.UUID) error
	SetSchedule(stylistID uuid.UUID, schedules []models.Schedule) error
	GetAvailableTimeSlots(stylistID uuid.UUID, date time.Time, duration int) ([]string, error)
	AddPortfolioItem(stylistID uuid.UUID, item *models.PortfolioItem) error
	GetPortfolioItems(stylistID uuid.UUID) ([]models.PortfolioItem, error)
	DeletePortfolioItem(stylistID uuid.UUID, itemID uuid.UUID) error
}
