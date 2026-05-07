package services

import (
	"errors"
	"fmt"
	"hair-salon-management/config"
	"hair-salon-management/models"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StylistService struct{}

func NewStylistService() *StylistService {
	return &StylistService{}
}

func (s *StylistService) Create(stylist *models.Stylist) error {
	if err := s.validateStylist(stylist); err != nil {
		return err
	}
	return config.DB.Create(stylist).Error
}

func (s *StylistService) validateStylist(stylist *models.Stylist) error {
	if stylist.Name == "" {
		return errors.New("name is required")
	}
	if stylist.Phone == "" {
		return errors.New("phone is required")
	}
	if !s.isValidPhone(stylist.Phone) {
		return errors.New("invalid phone number format")
	}
	if stylist.Email != "" && !s.isValidEmail(stylist.Email) {
		return errors.New("invalid email format")
	}
	return nil
}

func (s *StylistService) isValidPhone(phone string) bool {
	if len(phone) < 11 || len(phone) > 15 {
		return false
	}
	for _, c := range phone {
		if (c < '0' || c > '9') && c != '-' && c != ' ' && c != '+' {
			return false
		}
	}
	return true
}

func (s *StylistService) isValidEmail(email string) bool {
	hasAt := false
	hasDot := false
	for i, c := range email {
		if c == '@' {
			if i == 0 || hasAt {
				return false
			}
			hasAt = true
		}
		if c == '.' && hasAt && i > 0 && i < len(email)-1 {
			hasDot = true
		}
	}
	return hasAt && hasDot
}

func (s *StylistService) GetByID(id uuid.UUID) (*models.Stylist, error) {
	var stylist models.Stylist
	err := config.DB.Preload("Skills").Preload("Schedules").Preload("PortfolioItems").
		First(&stylist, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &stylist, nil
}

func (s *StylistService) GetAll(activeOnly bool) ([]models.Stylist, error) {
	var stylists []models.Stylist
	query := config.DB.Preload("Skills").Preload("Schedules").Preload("PortfolioItems")
	
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	
	err := query.Find(&stylists).Error
	return stylists, err
}

func (s *StylistService) Update(stylist *models.Stylist) error {
	return config.DB.Save(stylist).Error
}

func (s *StylistService) UpdatePartial(id uuid.UUID, updates map[string]interface{}) error {
	snakeCaseUpdates := convertMapKeysToSnakeCase(updates)
	return config.DB.Model(&models.Stylist{}).Where("id = ?", id).Updates(snakeCaseUpdates).Error
}

func (s *StylistService) Delete(id uuid.UUID) error {
	return config.DB.Delete(&models.Stylist{}, "id = ?", id).Error
}

func (s *StylistService) AddSkill(stylistID uuid.UUID, skillID uuid.UUID) error {
	stylist, err := s.GetByID(stylistID)
	if err != nil {
		return err
	}
	if stylist == nil {
		return errors.New("stylist not found")
	}

	var skill models.Skill
	if err := config.DB.First(&skill, "id = ?", skillID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("skill not found")
		}
		return err
	}

	return config.DB.Model(stylist).Association("Skills").Append(&skill)
}

func (s *StylistService) RemoveSkill(stylistID uuid.UUID, skillID uuid.UUID) error {
	stylist, err := s.GetByID(stylistID)
	if err != nil {
		return err
	}
	if stylist == nil {
		return errors.New("stylist not found")
	}

	var skill models.Skill
	if err := config.DB.First(&skill, "id = ?", skillID).Error; err != nil {
		return err
	}

	return config.DB.Model(stylist).Association("Skills").Delete(&skill)
}

func (s *StylistService) SetSchedule(stylistID uuid.UUID, schedules []models.Schedule) error {
	stylist, err := s.GetByID(stylistID)
	if err != nil {
		return err
	}
	if stylist == nil {
		return errors.New("stylist not found")
	}

	var newSchedules []models.Schedule
	for i := range schedules {
		newSchedule := models.Schedule{
			StylistID:    stylistID,
			DayOfWeek:    schedules[i].DayOfWeek,
			StartTime:    schedules[i].StartTime,
			EndTime:      schedules[i].EndTime,
			IsWorkingDay: schedules[i].IsWorkingDay,
		}
		if err := s.validateSchedule(&newSchedule); err != nil {
			return err
		}
		newSchedules = append(newSchedules, newSchedule)
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.Schedule{}, "stylist_id = ?", stylistID).Error; err != nil {
			return err
		}
		if len(newSchedules) > 0 {
			if err := tx.Create(&newSchedules).Error; err != nil {
				return err
			}
		}
		return nil
	})

	return err
}

func (s *StylistService) validateSchedule(schedule *models.Schedule) error {
	if schedule.StartTime >= schedule.EndTime {
		return errors.New("start time must be before end time")
	}

	startMinutes, err := s.timeToMinutes(schedule.StartTime)
	if err != nil {
		return err
	}
	endMinutes, err := s.timeToMinutes(schedule.EndTime)
	if err != nil {
		return err
	}

	dailyHours := float64(endMinutes-startMinutes) / 60.0
	if dailyHours > 24 {
		return errors.New("daily hours cannot exceed 24")
	}

	return nil
}

func (s *StylistService) timeToMinutes(timeStr string) (int, error) {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 2 {
		return 0, errors.New("invalid time format")
	}
	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, err
	}
	minutes, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, err
	}
	return hours*60 + minutes, nil
}

func (s *StylistService) CheckWorkingHours(stylistID uuid.UUID, date time.Time, startTime, endTime string) (bool, error) {
	stylist, err := s.GetByID(stylistID)
	if err != nil {
		return false, err
	}
	if stylist == nil {
		return false, errors.New("stylist not found")
	}

	dayOfWeek := s.getDayOfWeek(date.Weekday())
	
	var schedule *models.Schedule
	for i := range stylist.Schedules {
		if stylist.Schedules[i].DayOfWeek == dayOfWeek {
			schedule = &stylist.Schedules[i]
			break
		}
	}

	if schedule == nil || !schedule.IsWorkingDay {
		return false, nil
	}

	if startTime < schedule.StartTime || endTime > schedule.EndTime {
		return false, nil
	}

	startMinutes, _ := s.timeToMinutes(startTime)
	endMinutes, _ := s.timeToMinutes(endTime)
	durationHours := float64(endMinutes-startMinutes) / 60.0

	weeklyHours, err := s.calculateWeeklyHours(stylistID, date)
	if err != nil {
		return false, err
	}

	if weeklyHours+durationHours > float64(stylist.MaxWeeklyHours) {
		return false, errors.New("exceeds maximum weekly hours")
	}

	dailyHours, err := s.calculateDailyHours(stylistID, date)
	if err != nil {
		return false, err
	}

	if dailyHours+durationHours > float64(stylist.MaxDailyHours) {
		return false, errors.New("exceeds maximum daily hours")
	}

	return true, nil
}

func (s *StylistService) getDayOfWeek(weekday time.Weekday) models.DayOfWeek {
	switch weekday {
	case time.Monday:
		return models.DayMonday
	case time.Tuesday:
		return models.DayTuesday
	case time.Wednesday:
		return models.DayWednesday
	case time.Thursday:
		return models.DayThursday
	case time.Friday:
		return models.DayFriday
	case time.Saturday:
		return models.DaySaturday
	case time.Sunday:
		return models.DaySunday
	default:
		return models.DayMonday
	}
}

func (s *StylistService) calculateWeeklyHours(stylistID uuid.UUID, date time.Time) (float64, error) {
	weekStart := date.AddDate(0, 0, -int(date.Weekday()-time.Monday))
	weekEnd := weekStart.AddDate(0, 0, 6)

	var appointments []models.Appointment
	err := config.DB.Where("stylist_id = ? AND appointment_date >= ? AND appointment_date <= ? AND status IN ?",
		stylistID, weekStart, weekEnd, []models.AppointmentStatus{
			models.AppointmentStatusConfirmed,
			models.AppointmentStatusCompleted,
		}).Find(&appointments).Error
	if err != nil {
		return 0, err
	}

	var totalHours float64
	for _, apt := range appointments {
		startMinutes, _ := s.timeToMinutes(apt.StartTime)
		endMinutes, _ := s.timeToMinutes(apt.EndTime)
		totalHours += float64(endMinutes-startMinutes) / 60.0
	}

	return totalHours, nil
}

func (s *StylistService) calculateDailyHours(stylistID uuid.UUID, date time.Time) (float64, error) {
	var appointments []models.Appointment
	err := config.DB.Where("stylist_id = ? AND DATE(appointment_date) = DATE(?) AND status IN ?",
		stylistID, date, []models.AppointmentStatus{
			models.AppointmentStatusConfirmed,
			models.AppointmentStatusCompleted,
		}).Find(&appointments).Error
	if err != nil {
		return 0, err
	}

	var totalHours float64
	for _, apt := range appointments {
		startMinutes, _ := s.timeToMinutes(apt.StartTime)
		endMinutes, _ := s.timeToMinutes(apt.EndTime)
		totalHours += float64(endMinutes-startMinutes) / 60.0
	}

	return totalHours, nil
}

func (s *StylistService) GetAvailableTimeSlots(stylistID uuid.UUID, date time.Time, duration int) ([]string, error) {
	stylist, err := s.GetByID(stylistID)
	if err != nil {
		return nil, err
	}
	if stylist == nil {
		return nil, errors.New("stylist not found")
	}

	dayOfWeek := s.getDayOfWeek(date.Weekday())
	
	var schedule *models.Schedule
	for i := range stylist.Schedules {
		if stylist.Schedules[i].DayOfWeek == dayOfWeek {
			schedule = &stylist.Schedules[i]
			break
		}
	}

	if schedule == nil || !schedule.IsWorkingDay {
		return []string{}, nil
	}

	startMinutes, _ := s.timeToMinutes(schedule.StartTime)
	endMinutes, _ := s.timeToMinutes(schedule.EndTime)

	var appointments []models.Appointment
	err = config.DB.Where("stylist_id = ? AND DATE(appointment_date) = DATE(?) AND status IN ?",
		stylistID, date, []models.AppointmentStatus{
			models.AppointmentStatusPending,
			models.AppointmentStatusConfirmed,
		}).Find(&appointments).Error
	if err != nil {
		return nil, err
	}

	type timeSlot struct {
		start int
		end   int
	}

	var bookedSlots []timeSlot
	for _, apt := range appointments {
		aptStart, _ := s.timeToMinutes(apt.StartTime)
		aptEnd, _ := s.timeToMinutes(apt.EndTime)
		bookedSlots = append(bookedSlots, timeSlot{start: aptStart, end: aptEnd})
	}

	sort.Slice(bookedSlots, func(i, j int) bool {
		return bookedSlots[i].start < bookedSlots[j].start
	})

	var availableSlots []string
	currentTime := startMinutes

	for _, slot := range bookedSlots {
		for currentTime+duration <= slot.start {
			availableSlots = append(availableSlots, s.minutesToTime(currentTime))
			currentTime += 30
		}
		if slot.end > currentTime {
			currentTime = slot.end
		}
	}

	for currentTime+duration <= endMinutes {
		availableSlots = append(availableSlots, s.minutesToTime(currentTime))
		currentTime += 30
	}

	return availableSlots, nil
}

func (s *StylistService) minutesToTime(minutes int) string {
	hours := minutes / 60
	mins := minutes % 60
	return fmt.Sprintf("%02d:%02d", hours, mins)
}

func (s *StylistService) AddPortfolioItem(stylistID uuid.UUID, item *models.PortfolioItem) error {
	item.StylistID = stylistID
	return config.DB.Create(item).Error
}

func (s *StylistService) GetPortfolioItems(stylistID uuid.UUID) ([]models.PortfolioItem, error) {
	var items []models.PortfolioItem
	err := config.DB.Where("stylist_id = ?", stylistID).Order("sort_order ASC, created_at DESC").Find(&items).Error
	return items, err
}

func (s *StylistService) DeletePortfolioItem(stylistID uuid.UUID, itemID uuid.UUID) error {
	return config.DB.Delete(&models.PortfolioItem{}, "id = ? AND stylist_id = ?", itemID, stylistID).Error
}

func (s *StylistService) GetStylistsBySkill(skillID uuid.UUID) ([]models.Stylist, error) {
	var stylists []models.Stylist
	err := config.DB.Joins("JOIN stylist_skills ON stylist_skills.stylist_id = stylists.id").
		Where("stylist_skills.skill_id = ? AND stylists.is_active = ?", skillID, true).
		Preload("Skills").
		Find(&stylists).Error
	return stylists, err
}
