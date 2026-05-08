package services

import (
	"hair-salon-management/config"
	"hair-salon-management/models"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupAppointmentTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:?_loc=auto"), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	err = db.AutoMigrate(
		&models.Skill{},
		&models.Stylist{},
		&models.PortfolioItem{},
		&models.Schedule{},
		&models.Service{},
		&models.Customer{},
		&models.Appointment{},
		&models.MembershipCard{},
		&models.MembershipTransaction{},
	)
	assert.NoError(t, err)

	config.DB = db
}

func seedAppointmentData(t *testing.T) (stylistID, customerID, serviceID uuid.UUID) {
	t.Helper()

	stylistID = uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Appointment Stylist",
		Phone:          "13800138010",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
		Schedules: []models.Schedule{
			{
				ID:           uuid.New(),
				StylistID:    stylistID,
				DayOfWeek:    models.DayMonday,
				StartTime:    "09:00",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
			{
				ID:           uuid.New(),
				StylistID:    stylistID,
				DayOfWeek:    models.DayTuesday,
				StartTime:    "09:00",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
		},
	}
	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	customerID = uuid.New()
	customer := &models.Customer{ID: customerID, Name: "Appointment Customer", Phone: "13900139010"}
	err = config.DB.Create(customer).Error
	assert.NoError(t, err)

	serviceID = uuid.New()
	svc := &models.Service{ID: serviceID, Name: "Haircut", Category: models.ServiceCategoryWashCutBlow, Price: 100, Duration: 60}
	err = config.DB.Create(svc).Error
	assert.NoError(t, err)

	return stylistID, customerID, serviceID
}

func TestAppointmentService_CalculateEndTime(t *testing.T) {
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	tests := []struct {
		name             string
		startTime        string
		durationMinutes  int
		expectedEnd      string
		expectErr        bool
	}{
		{"normal 60min", "09:00", 60, "10:00", false},
		{"normal 30min", "09:30", 30, "10:00", false},
		{"normal 90min", "09:00", 90, "10:30", false},
		{"zero duration", "09:00", 0, "09:00", false},
		{"invalid start time", "invalid", 60, "", true},
		{"cross noon", "11:30", 60, "12:30", false},
		{"end of day", "23:00", 60, "24:00", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.calculateEndTime(tt.startTime, tt.durationMinutes)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedEnd, result)
			}
		})
	}
}

func TestAppointmentService_CheckTimeConflict(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	existingAppt := &models.Appointment{
		ID:             uuid.New(),
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "10:00",
		EndTime:        "11:00",
		Status:         models.AppointmentStatusConfirmed,
	}
	err := config.DB.Create(existingAppt).Error
	assert.NoError(t, err)

	tests := []struct {
		name        string
		startTime   string
		endTime     string
		expectConflict bool
	}{
		{"no conflict before", "09:00", "10:00", false},
		{"no conflict after", "11:00", "12:00", false},
		{"overlaps start", "09:30", "10:30", true},
		{"overlaps end", "10:30", "11:30", true},
		{"completely inside", "10:15", "10:45", true},
		{"completely contains", "09:00", "12:00", true},
		{"exact same time", "10:00", "11:00", true},
		{"adjacent before no conflict", "09:00", "10:00", false},
		{"adjacent after no conflict", "11:00", "12:00", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newAppt := &models.Appointment{
				ID:             uuid.New(),
				CustomerID:     customerID,
				StylistID:      stylistID,
				ServiceID:      serviceID,
				AppointmentDate: monday,
				StartTime:      tt.startTime,
				EndTime:        tt.endTime,
			}
			hasConflict, err := svc.checkTimeConflict(newAppt)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectConflict, hasConflict, "startTime=%s, endTime=%s", tt.startTime, tt.endTime)
		})
	}
}

func TestAppointmentService_CheckTimeConflict_CancelledNotCounted(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	cancelledAppt := &models.Appointment{
		ID:             uuid.New(),
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "10:00",
		EndTime:        "11:00",
		Status:         models.AppointmentStatusCancelled,
	}
	err := config.DB.Create(cancelledAppt).Error
	assert.NoError(t, err)

	newAppt := &models.Appointment{
		ID:             uuid.New(),
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "10:00",
		EndTime:        "11:00",
	}
	hasConflict, err := svc.checkTimeConflict(newAppt)
	assert.NoError(t, err)
	assert.False(t, hasConflict)
}

func TestAppointmentService_Create_Success(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
	}

	err := svc.Create(appointment)
	assert.NoError(t, err)
	assert.Equal(t, "10:00", appointment.EndTime)
	assert.Equal(t, models.AppointmentStatusPending, appointment.Status)
	assert.Equal(t, float64(100), appointment.TotalPrice)
}

func TestAppointmentService_Create_ServiceNotFound(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	_, customerID, _ := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      uuid.New(),
		ServiceID:      uuid.New(),
		AppointmentDate: monday,
		StartTime:      "09:00",
	}

	err := svc.Create(appointment)
	assert.Error(t, err)
	assert.Equal(t, "service not found", err.Error())
}

func TestAppointmentService_Create_StylistNotAvailable(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	sunday := getTestDate(time.Sunday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: sunday,
		StartTime:      "09:00",
	}

	err := svc.Create(appointment)
	assert.Error(t, err)
	assert.Equal(t, "stylist is not available at this time", err.Error())
}

func TestAppointmentService_Create_TimeConflict(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	existingAppt := &models.Appointment{
		ID:             uuid.New(),
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusConfirmed,
	}
	err := config.DB.Create(existingAppt).Error
	assert.NoError(t, err)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:30",
	}

	err = svc.Create(appointment)
	assert.Error(t, err)
	assert.Equal(t, "time slot conflicts with existing appointment", err.Error())
}

func TestAppointmentService_GetByID(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusPending,
		TotalPrice:     100,
	}
	err := config.DB.Create(appointment).Error
	assert.NoError(t, err)

	found, err := svc.GetByID(appointment.ID)
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, appointment.ID, found.ID)

	notFound, err := svc.GetByID(uuid.New())
	assert.NoError(t, err)
	assert.Nil(t, notFound)
}

func TestAppointmentService_GetByDate(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusPending,
		TotalPrice:     100,
	}
	err := config.DB.Create(appointment).Error
	assert.NoError(t, err)

	appointments, err := svc.GetByDate(monday)
	assert.NoError(t, err)
	assert.Len(t, appointments, 1)
}

func TestAppointmentService_GetByStylist(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusPending,
		TotalPrice:     100,
	}
	err := config.DB.Create(appointment).Error
	assert.NoError(t, err)

	appointments, err := svc.GetByStylist(stylistID, monday, monday)
	assert.NoError(t, err)
	assert.Len(t, appointments, 1)

	appointments, err = svc.GetByStylist(stylistID, time.Time{}, time.Time{})
	assert.NoError(t, err)
	assert.Len(t, appointments, 1)
}

func TestAppointmentService_GetByCustomer(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusPending,
		TotalPrice:     100,
	}
	err := config.DB.Create(appointment).Error
	assert.NoError(t, err)

	appointments, err := svc.GetByCustomer(customerID)
	assert.NoError(t, err)
	assert.Len(t, appointments, 1)
}

func TestAppointmentService_UpdateStatus(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusPending,
		TotalPrice:     100,
	}
	err := config.DB.Create(appointment).Error
	assert.NoError(t, err)

	err = svc.UpdateStatus(appointment.ID, models.AppointmentStatusConfirmed, false, nil)
	assert.NoError(t, err)

	found, err := svc.GetByID(appointment.ID)
	assert.NoError(t, err)
	assert.Equal(t, models.AppointmentStatusConfirmed, found.Status)
}

func TestAppointmentService_UpdateStatus_NotFound(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	err := svc.UpdateStatus(uuid.New(), models.AppointmentStatusConfirmed, false, nil)
	assert.Error(t, err)
	assert.Equal(t, "appointment not found", err.Error())
}

func TestAppointmentService_Delete(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusPending,
		TotalPrice:     100,
	}
	err := config.DB.Create(appointment).Error
	assert.NoError(t, err)

	err = svc.Delete(appointment.ID)
	assert.NoError(t, err)

	found, err := svc.GetByID(appointment.ID)
	assert.NoError(t, err)
	assert.Nil(t, found)
}

func TestAppointmentService_Update_Success(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusPending,
		TotalPrice:     100,
	}
	err := config.DB.Create(appointment).Error
	assert.NoError(t, err)

	appointment.StartTime = "14:00"
	err = svc.Update(appointment)
	assert.NoError(t, err)
	assert.Equal(t, "15:00", appointment.EndTime)
}

func TestAppointmentService_Update_ServiceNotFound(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, _ := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	appointment := &models.Appointment{
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      uuid.New(),
		AppointmentDate: monday,
		StartTime:      "09:00",
		EndTime:        "10:00",
		Status:         models.AppointmentStatusPending,
		TotalPrice:     100,
	}

	err := svc.Update(appointment)
	assert.Error(t, err)
	assert.Equal(t, "service not found", err.Error())
}

func TestAppointmentService_CheckStylistConflict(t *testing.T) {
	setupAppointmentTestDB(t)
	svc := &AppointmentService{
		stylistService: &StylistService{},
		serviceService: &ServiceService{},
		membershipService: &MembershipService{},
	}

	stylistID, customerID, serviceID := seedAppointmentData(t)
	monday := getTestDate(time.Monday)

	existingAppt := &models.Appointment{
		ID:             uuid.New(),
		CustomerID:     customerID,
		StylistID:      stylistID,
		ServiceID:      serviceID,
		AppointmentDate: monday,
		StartTime:      "10:00",
		EndTime:        "11:00",
		Status:         models.AppointmentStatusPending,
	}
	err := config.DB.Create(existingAppt).Error
	assert.NoError(t, err)

	tests := []struct {
		name           string
		startTime      string
		endTime        string
		expectConflict bool
	}{
		{"overlapping before", "09:30", "10:30", true},
		{"overlapping after", "10:30", "11:30", true},
		{"no conflict before", "09:00", "10:00", false},
		{"no conflict after", "11:00", "12:00", false},
		{"contains existing", "09:00", "12:00", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasConflict, err := svc.checkStylistConflict(stylistID, monday, tt.startTime, tt.endTime)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectConflict, hasConflict)
		})
	}
}
