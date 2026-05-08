package handlers

import (
	"hair-salon-management/models"
	"time"

	"github.com/google/uuid"
)

type mockAppointmentService struct {
	createFn              func(appointment *models.Appointment) error
	getByIDFn             func(id uuid.UUID) (*models.Appointment, error)
	getByDateFn           func(date time.Time) ([]models.Appointment, error)
	getByStylistFn        func(stylistID uuid.UUID, startDate, endDate time.Time) ([]models.Appointment, error)
	getByCustomerFn       func(customerID uuid.UUID) ([]models.Appointment, error)
	updateStatusFn        func(id uuid.UUID, status models.AppointmentStatus, useMembership bool, cardID *uuid.UUID) error
	updateFn              func(appointment *models.Appointment) error
	deleteFn              func(id uuid.UUID) error
	getAvailableStylistsFn func(serviceID uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error)
	getAllAvailableSlotsFn func(date time.Time, serviceID uuid.UUID) (map[uuid.UUID][]string, error)
}

func (m *mockAppointmentService) Create(appointment *models.Appointment) error {
	return m.createFn(appointment)
}
func (m *mockAppointmentService) GetByID(id uuid.UUID) (*models.Appointment, error) {
	return m.getByIDFn(id)
}
func (m *mockAppointmentService) GetByDate(date time.Time) ([]models.Appointment, error) {
	return m.getByDateFn(date)
}
func (m *mockAppointmentService) GetByStylist(stylistID uuid.UUID, startDate, endDate time.Time) ([]models.Appointment, error) {
	return m.getByStylistFn(stylistID, startDate, endDate)
}
func (m *mockAppointmentService) GetByCustomer(customerID uuid.UUID) ([]models.Appointment, error) {
	return m.getByCustomerFn(customerID)
}
func (m *mockAppointmentService) UpdateStatus(id uuid.UUID, status models.AppointmentStatus, useMembership bool, cardID *uuid.UUID) error {
	return m.updateStatusFn(id, status, useMembership, cardID)
}
func (m *mockAppointmentService) Update(appointment *models.Appointment) error {
	return m.updateFn(appointment)
}
func (m *mockAppointmentService) Delete(id uuid.UUID) error {
	return m.deleteFn(id)
}
func (m *mockAppointmentService) GetAvailableStylists(serviceID uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error) {
	return m.getAvailableStylistsFn(serviceID, date, startTime)
}
func (m *mockAppointmentService) GetAllAvailableSlots(date time.Time, serviceID uuid.UUID) (map[uuid.UUID][]string, error) {
	return m.getAllAvailableSlotsFn(date, serviceID)
}

type mockStylistService struct {
	createFn              func(stylist *models.Stylist) error
	getByIDFn             func(id uuid.UUID) (*models.Stylist, error)
	getAllFn              func(activeOnly bool) ([]models.Stylist, error)
	updatePartialFn       func(id uuid.UUID, updates map[string]interface{}) error
	deleteFn              func(id uuid.UUID) error
	addSkillFn            func(stylistID uuid.UUID, skillID uuid.UUID) error
	removeSkillFn         func(stylistID uuid.UUID, skillID uuid.UUID) error
	setScheduleFn         func(stylistID uuid.UUID, schedules []models.Schedule) error
	getAvailableTimeSlotsFn func(stylistID uuid.UUID, date time.Time, duration int) ([]string, error)
	addPortfolioItemFn    func(stylistID uuid.UUID, item *models.PortfolioItem) error
	getPortfolioItemsFn   func(stylistID uuid.UUID) ([]models.PortfolioItem, error)
	deletePortfolioItemFn func(stylistID uuid.UUID, itemID uuid.UUID) error
}

func (m *mockStylistService) Create(stylist *models.Stylist) error {
	return m.createFn(stylist)
}
func (m *mockStylistService) GetByID(id uuid.UUID) (*models.Stylist, error) {
	return m.getByIDFn(id)
}
func (m *mockStylistService) GetAll(activeOnly bool) ([]models.Stylist, error) {
	return m.getAllFn(activeOnly)
}
func (m *mockStylistService) UpdatePartial(id uuid.UUID, updates map[string]interface{}) error {
	return m.updatePartialFn(id, updates)
}
func (m *mockStylistService) Delete(id uuid.UUID) error {
	return m.deleteFn(id)
}
func (m *mockStylistService) AddSkill(stylistID uuid.UUID, skillID uuid.UUID) error {
	return m.addSkillFn(stylistID, skillID)
}
func (m *mockStylistService) RemoveSkill(stylistID uuid.UUID, skillID uuid.UUID) error {
	return m.removeSkillFn(stylistID, skillID)
}
func (m *mockStylistService) SetSchedule(stylistID uuid.UUID, schedules []models.Schedule) error {
	return m.setScheduleFn(stylistID, schedules)
}
func (m *mockStylistService) GetAvailableTimeSlots(stylistID uuid.UUID, date time.Time, duration int) ([]string, error) {
	return m.getAvailableTimeSlotsFn(stylistID, date, duration)
}
func (m *mockStylistService) AddPortfolioItem(stylistID uuid.UUID, item *models.PortfolioItem) error {
	return m.addPortfolioItemFn(stylistID, item)
}
func (m *mockStylistService) GetPortfolioItems(stylistID uuid.UUID) ([]models.PortfolioItem, error) {
	return m.getPortfolioItemsFn(stylistID)
}
func (m *mockStylistService) DeletePortfolioItem(stylistID uuid.UUID, itemID uuid.UUID) error {
	return m.deletePortfolioItemFn(stylistID, itemID)
}
