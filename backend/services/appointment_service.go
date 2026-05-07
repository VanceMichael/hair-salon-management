package services

import (
	"errors"
	"fmt"
	"hair-salon-management/config"
	"hair-salon-management/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AppointmentService struct {
	stylistService *StylistService
	serviceService *ServiceService
	membershipService *MembershipService
}

func NewAppointmentService() *AppointmentService {
	return &AppointmentService{
		stylistService: NewStylistService(),
		serviceService: NewServiceService(),
		membershipService: NewMembershipService(),
	}
}

func (s *AppointmentService) Create(appointment *models.Appointment) error {
	service, err := s.serviceService.GetByID(appointment.ServiceID)
	if err != nil {
		return err
	}
	if service == nil {
		return errors.New("service not found")
	}

	endTime, err := s.calculateEndTime(appointment.StartTime, service.Duration)
	if err != nil {
		return err
	}
	appointment.EndTime = endTime
	appointment.TotalPrice = service.Price
	appointment.Status = models.AppointmentStatusPending

	available, err := s.stylistService.CheckWorkingHours(appointment.StylistID, appointment.AppointmentDate, appointment.StartTime, appointment.EndTime)
	if err != nil {
		return err
	}
	if !available {
		return errors.New("stylist is not available at this time")
	}

	hasConflict, err := s.checkTimeConflict(appointment)
	if err != nil {
		return err
	}
	if hasConflict {
		return errors.New("time slot conflicts with existing appointment")
	}

	return config.DB.Create(appointment).Error
}

func (s *AppointmentService) calculateEndTime(startTime string, durationMinutes int) (string, error) {
	startMinutes, err := s.stylistService.timeToMinutes(startTime)
	if err != nil {
		return "", err
	}
	endMinutes := startMinutes + durationMinutes
	return s.stylistService.minutesToTime(endMinutes), nil
}

func (s *AppointmentService) checkTimeConflict(appointment *models.Appointment) (bool, error) {
	var appointments []models.Appointment
	err := config.DB.Where("stylist_id = ? AND DATE(appointment_date) = DATE(?) AND status IN ? AND id != ?",
		appointment.StylistID, appointment.AppointmentDate,
		[]models.AppointmentStatus{
			models.AppointmentStatusPending,
			models.AppointmentStatusConfirmed,
		}, appointment.ID).Find(&appointments).Error
	if err != nil {
		return false, err
	}

	apptStart, _ := s.stylistService.timeToMinutes(appointment.StartTime)
	apptEnd, _ := s.stylistService.timeToMinutes(appointment.EndTime)

	for _, existing := range appointments {
		existStart, _ := s.stylistService.timeToMinutes(existing.StartTime)
		existEnd, _ := s.stylistService.timeToMinutes(existing.EndTime)

		if apptStart < existEnd && apptEnd > existStart {
			return true, nil
		}
	}

	return false, nil
}

func (s *AppointmentService) GetByID(id uuid.UUID) (*models.Appointment, error) {
	var appointment models.Appointment
	err := config.DB.Preload("Customer").Preload("Stylist").Preload("Service").
		First(&appointment, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &appointment, nil
}

func (s *AppointmentService) GetByDate(date time.Time) ([]models.Appointment, error) {
	var appointments []models.Appointment
	err := config.DB.Preload("Customer").Preload("Stylist").Preload("Service").
		Where("DATE(appointment_date) = DATE(?)", date).
		Order("start_time ASC").Find(&appointments).Error
	return appointments, err
}

func (s *AppointmentService) GetByStylist(stylistID uuid.UUID, startDate, endDate time.Time) ([]models.Appointment, error) {
	var appointments []models.Appointment
	query := config.DB.Preload("Customer").Preload("Stylist").Preload("Service").
		Where("stylist_id = ?", stylistID)

	if !startDate.IsZero() {
		query = query.Where("appointment_date >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("appointment_date <= ?", endDate)
	}

	err := query.Order("appointment_date DESC, start_time DESC").Find(&appointments).Error
	return appointments, err
}

func (s *AppointmentService) GetByCustomer(customerID uuid.UUID) ([]models.Appointment, error) {
	var appointments []models.Appointment
	err := config.DB.Preload("Customer").Preload("Stylist").Preload("Service").
		Where("customer_id = ?", customerID).
		Order("appointment_date DESC, start_time DESC").Find(&appointments).Error
	return appointments, err
}

func (s *AppointmentService) UpdateStatus(id uuid.UUID, status models.AppointmentStatus, useMembership bool, cardID *uuid.UUID) error {
	appointment, err := s.GetByID(id)
	if err != nil {
		return err
	}
	if appointment == nil {
		return errors.New("appointment not found")
	}

	if status == models.AppointmentStatusCompleted && useMembership && cardID != nil {
		err = s.membershipService.Consume(*cardID, appointment.TotalPrice, fmt.Sprintf("预约消费: %s", appointment.Service.Name), &appointment.ID)
		if err != nil {
			return err
		}
		appointment.UsedMembership = true
	}

	appointment.Status = status
	return config.DB.Save(appointment).Error
}

func (s *AppointmentService) Update(appointment *models.Appointment) error {
	service, err := s.serviceService.GetByID(appointment.ServiceID)
	if err != nil {
		return err
	}
	if service == nil {
		return errors.New("service not found")
	}

	endTime, err := s.calculateEndTime(appointment.StartTime, service.Duration)
	if err != nil {
		return err
	}
	appointment.EndTime = endTime
	appointment.TotalPrice = service.Price

	available, err := s.stylistService.CheckWorkingHours(appointment.StylistID, appointment.AppointmentDate, appointment.StartTime, appointment.EndTime)
	if err != nil {
		return err
	}
	if !available {
		return errors.New("stylist is not available at this time")
	}

	hasConflict, err := s.checkTimeConflict(appointment)
	if err != nil {
		return err
	}
	if hasConflict {
		return errors.New("time slot conflicts with existing appointment")
	}

	return config.DB.Save(appointment).Error
}

func (s *AppointmentService) Delete(id uuid.UUID) error {
	return config.DB.Delete(&models.Appointment{}, "id = ?", id).Error
}

func (s *AppointmentService) GetAvailableStylists(serviceID uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error) {
	service, err := s.serviceService.GetByID(serviceID)
	if err != nil {
		return nil, err
	}
	if service == nil {
		return nil, errors.New("service not found")
	}

	endTime, err := s.calculateEndTime(startTime, service.Duration)
	if err != nil {
		return nil, err
	}

	var allStylists []models.Stylist
	err = config.DB.Where("is_active = ?", true).Preload("Skills").Preload("Schedules").Find(&allStylists).Error
	if err != nil {
		return nil, err
	}

	var availableStylists []models.Stylist
	for _, stylist := range allStylists {
		available, err := s.stylistService.CheckWorkingHours(stylist.ID, date, startTime, endTime)
		if err != nil {
			continue
		}
		if !available {
			continue
		}

		hasConflict, err := s.checkStylistConflict(stylist.ID, date, startTime, endTime)
		if err != nil {
			continue
		}
		if !hasConflict {
			availableStylists = append(availableStylists, stylist)
		}
	}

	return availableStylists, nil
}

func (s *AppointmentService) checkStylistConflict(stylistID uuid.UUID, date time.Time, startTime, endTime string) (bool, error) {
	var appointments []models.Appointment
	err := config.DB.Where("stylist_id = ? AND DATE(appointment_date) = DATE(?) AND status IN ?",
		stylistID, date,
		[]models.AppointmentStatus{
			models.AppointmentStatusPending,
			models.AppointmentStatusConfirmed,
		}).Find(&appointments).Error
	if err != nil {
		return false, err
	}

	apptStart, _ := s.stylistService.timeToMinutes(startTime)
	apptEnd, _ := s.stylistService.timeToMinutes(endTime)

	for _, existing := range appointments {
		existStart, _ := s.stylistService.timeToMinutes(existing.StartTime)
		existEnd, _ := s.stylistService.timeToMinutes(existing.EndTime)

		if apptStart < existEnd && apptEnd > existStart {
			return true, nil
		}
	}

	return false, nil
}

func (s *AppointmentService) GetAllAvailableSlots(date time.Time, serviceID uuid.UUID) (map[uuid.UUID][]string, error) {
	service, err := s.serviceService.GetByID(serviceID)
	if err != nil {
		return nil, err
	}
	if service == nil {
		return nil, errors.New("service not found")
	}

	var stylists []models.Stylist
	err = config.DB.Where("is_active = ?", true).Preload("Schedules").Find(&stylists).Error
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID][]string)
	for _, stylist := range stylists {
		slots, err := s.stylistService.GetAvailableTimeSlots(stylist.ID, date, service.Duration)
		if err != nil {
			continue
		}
		if len(slots) > 0 {
			result[stylist.ID] = slots
		}
	}

	return result, nil
}
