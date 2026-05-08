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

func setupTestDB(t *testing.T) {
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

func TestTimeToMinutes(t *testing.T) {
	svc := &StylistService{}
	tests := []struct {
		name      string
		input     string
		expected  int
		expectErr bool
	}{
		{"normal time", "09:30", 570, false},
		{"midnight", "00:00", 0, false},
		{"end of day", "23:59", 1439, false},
		{"noon", "12:00", 720, false},
		{"single colon missing", "0930", 0, true},
		{"three parts", "09:30:00", 0, true},
		{"empty string", "", 0, true},
		{"non-numeric hours", "ab:30", 0, true},
		{"non-numeric minutes", "09:ab", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.timeToMinutes(tt.input)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestMinutesToTime(t *testing.T) {
	svc := &StylistService{}
	tests := []struct {
		name     string
		input    int
		expected string
	}{
		{"zero", 0, "00:00"},
		{"9:30", 570, "09:30"},
		{"noon", 720, "12:00"},
		{"end of day", 1439, "23:59"},
		{"midnight plus one minute", 1, "00:01"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := svc.minutesToTime(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateSchedule(t *testing.T) {
	svc := &StylistService{}
	tests := []struct {
		name      string
		schedule  models.Schedule
		expectErr bool
		errMsg    string
	}{
		{
			"valid schedule",
			models.Schedule{StartTime: "09:00", EndTime: "17:00", IsWorkingDay: true},
			false, "",
		},
		{
			"start equals end",
			models.Schedule{StartTime: "09:00", EndTime: "09:00", IsWorkingDay: true},
			true, "start time must be before end time",
		},
		{
			"start after end via string comparison",
			models.Schedule{StartTime: "17:00", EndTime: "09:00", IsWorkingDay: true},
			true, "start time must be before end time",
		},
		{
			"invalid start time format",
			models.Schedule{StartTime: "invalid", EndTime: "17:00", IsWorkingDay: true},
			true, "",
		},
		{
			"invalid end time format",
			models.Schedule{StartTime: "09:00", EndTime: "invalid", IsWorkingDay: true},
			true, "",
		},
		{
			"exceeds 24 hours",
			models.Schedule{StartTime: "00:00", EndTime: "24:01", IsWorkingDay: true},
			true, "daily hours cannot exceed 24",
		},
		{
			"exactly 24 hours",
			models.Schedule{StartTime: "00:00", EndTime: "24:00", IsWorkingDay: true},
			false, "",
		},
		{
			"non-working day valid schedule",
			models.Schedule{StartTime: "09:00", EndTime: "17:00", IsWorkingDay: false},
			false, "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.validateSchedule(&tt.schedule)
			if tt.expectErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Equal(t, tt.errMsg, err.Error())
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCheckWorkingHours(t *testing.T) {
	setupTestDB(t)
	svc := &StylistService{}

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Test Stylist",
		Phone:          "13800138000",
		IsActive:       true,
		MaxDailyHours:  10,
		MaxWeeklyHours: 40,
	}
	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	mondaySchedule := &models.Schedule{
		ID:           uuid.New(),
		StylistID:    stylistID,
		DayOfWeek:    models.DayMonday,
		StartTime:    "09:00",
		EndTime:      "18:00",
		IsWorkingDay: true,
	}
	err = config.DB.Create(mondaySchedule).Error
	assert.NoError(t, err)

	sundaySchedule := &models.Schedule{
		ID:           uuid.New(),
		StylistID:    stylistID,
		DayOfWeek:    models.DaySunday,
		StartTime:    "09:00",
		EndTime:      "18:00",
		IsWorkingDay: false,
	}
	err = config.DB.Create(sundaySchedule).Error
	assert.NoError(t, err)
	err = config.DB.Model(sundaySchedule).Update("is_working_day", false).Error
	assert.NoError(t, err)

	monday := getTestDate(time.Monday)
	sunday := getTestDate(time.Sunday)

	tests := []struct {
		name        string
		stylistID   uuid.UUID
		date        time.Time
		startTime   string
		endTime     string
		expectAvail bool
		expectErr   bool
		errMsg      string
	}{
		{
			"within working hours",
			stylistID, monday, "10:00", "11:00",
			true, false, "",
		},
		{
			"start before schedule",
			stylistID, monday, "08:00", "10:00",
			false, false, "",
		},
		{
			"end after schedule",
			stylistID, monday, "17:00", "19:00",
			false, false, "",
		},
		{
			"non-working day",
			stylistID, sunday, "10:00", "11:00",
			false, false, "",
		},
		{
			"stylist not found",
			uuid.New(), monday, "10:00", "11:00",
			false, true, "stylist not found",
		},
		{
			"exact schedule boundaries",
			stylistID, monday, "09:00", "18:00",
			true, false, "",
		},
		{
			"zero duration within hours",
			stylistID, monday, "10:00", "10:00",
			true, false, "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			available, err := svc.CheckWorkingHours(tt.stylistID, tt.date, tt.startTime, tt.endTime)
			if tt.expectErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Equal(t, tt.errMsg, err.Error())
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectAvail, available)
			}
		})
	}
}

func TestCheckWorkingHours_ExceedsDailyLimit(t *testing.T) {
	setupTestDB(t)
	svc := &StylistService{}

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Busy Stylist",
		Phone:          "13800138001",
		IsActive:       true,
		MaxDailyHours:  2,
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
		},
	}
	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	customerID := uuid.New()
	customer := &models.Customer{ID: customerID, Name: "Test", Phone: "13900139001"}
	err = config.DB.Create(customer).Error
	assert.NoError(t, err)

	serviceID := uuid.New()
	svcModel := &models.Service{ID: serviceID, Name: "Cut", Category: models.ServiceCategoryWashCutBlow, Price: 100, Duration: 60}
	err = config.DB.Create(svcModel).Error
	assert.NoError(t, err)

	monday := getTestDate(time.Monday)

	existingAppt := &models.Appointment{
		ID:              uuid.New(),
		CustomerID:      customerID,
		StylistID:       stylistID,
		ServiceID:       serviceID,
		AppointmentDate: monday,
		StartTime:       "09:00",
		EndTime:         "11:00",
		Status:          models.AppointmentStatusConfirmed,
	}
	err = config.DB.Create(existingAppt).Error
	assert.NoError(t, err)

	available, err := svc.CheckWorkingHours(stylistID, monday, "14:00", "16:00")
	assert.Error(t, err)
	assert.Equal(t, "exceeds maximum daily hours", err.Error())
	assert.False(t, available)
}

func TestCheckWorkingHours_ExceedsWeeklyLimit(t *testing.T) {
	setupTestDB(t)
	svc := &StylistService{}

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Overworked Stylist",
		Phone:          "13800138002",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 5,
	}
	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	mondaySchedule := &models.Schedule{
		ID:           uuid.New(),
		StylistID:    stylistID,
		DayOfWeek:    models.DayMonday,
		StartTime:    "09:00",
		EndTime:      "18:00",
		IsWorkingDay: true,
	}
	err = config.DB.Create(mondaySchedule).Error
	assert.NoError(t, err)

	wednesday := getTestDate(time.Wednesday)
	wednesdayDay := svc.getDayOfWeek(wednesday.Weekday())
	wednesdaySchedule := &models.Schedule{
		ID:           uuid.New(),
		StylistID:    stylistID,
		DayOfWeek:    wednesdayDay,
		StartTime:    "09:00",
		EndTime:      "18:00",
		IsWorkingDay: true,
	}
	err = config.DB.Create(wednesdaySchedule).Error
	assert.NoError(t, err)

	customerID := uuid.New()
	customer := &models.Customer{ID: customerID, Name: "Test", Phone: "13900139002"}
	err = config.DB.Create(customer).Error
	assert.NoError(t, err)

	serviceID := uuid.New()
	svcModel := &models.Service{ID: serviceID, Name: "Cut", Category: models.ServiceCategoryWashCutBlow, Price: 100, Duration: 60}
	err = config.DB.Create(svcModel).Error
	assert.NoError(t, err)

	monday := getTestDate(time.Monday)

	existingAppt := &models.Appointment{
		ID:              uuid.New(),
		CustomerID:      customerID,
		StylistID:       stylistID,
		ServiceID:       serviceID,
		AppointmentDate: monday,
		StartTime:       "09:00",
		EndTime:         "13:00",
		Status:          models.AppointmentStatusConfirmed,
	}
	err = config.DB.Create(existingAppt).Error
	assert.NoError(t, err)

	available, err := svc.CheckWorkingHours(stylistID, wednesday, "09:00", "11:00")
	assert.Error(t, err)
	assert.Equal(t, "exceeds maximum weekly hours", err.Error())
	assert.False(t, available)
}

func TestGetAvailableTimeSlots(t *testing.T) {
	setupTestDB(t)
	svc := &StylistService{}

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Slot Stylist",
		Phone:          "13800138003",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
		Schedules: []models.Schedule{
			{
				ID:           uuid.New(),
				StylistID:    stylistID,
				DayOfWeek:    models.DayMonday,
				StartTime:    "09:00",
				EndTime:      "12:00",
				IsWorkingDay: true,
			},
		},
	}
	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	monday := getTestDate(time.Monday)

	slots, err := svc.GetAvailableTimeSlots(stylistID, monday, 60)
	assert.NoError(t, err)
	assert.Equal(t, []string{"09:00", "09:30", "10:00", "10:30", "11:00"}, slots)

	slots30, err := svc.GetAvailableTimeSlots(stylistID, monday, 30)
	assert.NoError(t, err)
	assert.Equal(t, []string{"09:00", "09:30", "10:00", "10:30", "11:00", "11:30"}, slots30)
}

func TestGetAvailableTimeSlots_WithBookedAppointments(t *testing.T) {
	setupTestDB(t)
	svc := &StylistService{}

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Booked Stylist",
		Phone:          "13800138004",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
		Schedules: []models.Schedule{
			{
				ID:           uuid.New(),
				StylistID:    stylistID,
				DayOfWeek:    models.DayMonday,
				StartTime:    "09:00",
				EndTime:      "17:00",
				IsWorkingDay: true,
			},
		},
	}
	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	customerID := uuid.New()
	customer := &models.Customer{ID: customerID, Name: "Test", Phone: "13900139003"}
	err = config.DB.Create(customer).Error
	assert.NoError(t, err)

	serviceID := uuid.New()
	svcModel := &models.Service{ID: serviceID, Name: "Cut", Category: models.ServiceCategoryWashCutBlow, Price: 100, Duration: 60}
	err = config.DB.Create(svcModel).Error
	assert.NoError(t, err)

	monday := getTestDate(time.Monday)

	bookedAppt := &models.Appointment{
		ID:              uuid.New(),
		CustomerID:      customerID,
		StylistID:       stylistID,
		ServiceID:       serviceID,
		AppointmentDate: monday,
		StartTime:       "10:00",
		EndTime:         "11:00",
		Status:          models.AppointmentStatusConfirmed,
	}
	err = config.DB.Create(bookedAppt).Error
	assert.NoError(t, err)

	slots, err := svc.GetAvailableTimeSlots(stylistID, monday, 60)
	assert.NoError(t, err)
	assert.Contains(t, slots, "09:00")
	assert.NotContains(t, slots, "10:00")
	assert.NotContains(t, slots, "10:30")
}

func TestGetAvailableTimeSlots_NonWorkingDay(t *testing.T) {
	setupTestDB(t)
	svc := &StylistService{}

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Day Off Stylist",
		Phone:          "13800138005",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
	}
	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	sundaySchedule := &models.Schedule{
		ID:           uuid.New(),
		StylistID:    stylistID,
		DayOfWeek:    models.DaySunday,
		StartTime:    "09:00",
		EndTime:      "17:00",
		IsWorkingDay: false,
	}
	err = config.DB.Create(sundaySchedule).Error
	assert.NoError(t, err)
	err = config.DB.Model(sundaySchedule).Update("is_working_day", false).Error
	assert.NoError(t, err)

	sunday := getTestDate(time.Sunday)
	slots, err := svc.GetAvailableTimeSlots(stylistID, sunday, 60)
	assert.NoError(t, err)
	assert.Empty(t, slots)
}

func TestGetAvailableTimeSlots_NoSchedule(t *testing.T) {
	setupTestDB(t)
	svc := &StylistService{}

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "No Schedule Stylist",
		Phone:          "13800138006",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
	}
	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	monday := getTestDate(time.Monday)
	slots, err := svc.GetAvailableTimeSlots(stylistID, monday, 60)
	assert.NoError(t, err)
	assert.Empty(t, slots)
}

func TestGetAvailableTimeSlots_StylistNotFound(t *testing.T) {
	setupTestDB(t)
	svc := &StylistService{}

	monday := getTestDate(time.Monday)
	slots, err := svc.GetAvailableTimeSlots(uuid.New(), monday, 60)
	assert.Error(t, err)
	assert.Nil(t, slots)
}

func TestValidateStylist(t *testing.T) {
	svc := &StylistService{}
	tests := []struct {
		name      string
		stylist   models.Stylist
		expectErr bool
		errMsg    string
	}{
		{
			"valid stylist",
			models.Stylist{Name: "Alice", Phone: "13800138000", Email: "alice@test.com"},
			false, "",
		},
		{
			"empty name",
			models.Stylist{Name: "", Phone: "13800138000"},
			true, "name is required",
		},
		{
			"empty phone",
			models.Stylist{Name: "Alice", Phone: ""},
			true, "phone is required",
		},
		{
			"invalid phone too short",
			models.Stylist{Name: "Alice", Phone: "123"},
			true, "invalid phone number format",
		},
		{
			"invalid phone too long",
			models.Stylist{Name: "Alice", Phone: "1234567890123456"},
			true, "invalid phone number format",
		},
		{
			"invalid phone with letters",
			models.Stylist{Name: "Alice", Phone: "1380abc8000"},
			true, "invalid phone number format",
		},
		{
			"valid phone with plus",
			models.Stylist{Name: "Alice", Phone: "+8613800138000"},
			false, "",
		},
		{
			"invalid email no at",
			models.Stylist{Name: "Alice", Phone: "13800138000", Email: "invalid-email"},
			true, "invalid email format",
		},
		{
			"invalid email starts with at",
			models.Stylist{Name: "Alice", Phone: "13800138000", Email: "@test.com"},
			true, "invalid email format",
		},
		{
			"empty email is valid",
			models.Stylist{Name: "Alice", Phone: "13800138000", Email: ""},
			false, "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.validateStylist(&tt.stylist)
			if tt.expectErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Equal(t, tt.errMsg, err.Error())
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsValidPhone(t *testing.T) {
	svc := &StylistService{}
	tests := []struct {
		name     string
		phone    string
		expected bool
	}{
		{"valid phone 11 digits", "13800138000", true},
		{"valid phone with plus", "+8613800138000", true},
		{"valid phone 15 digits", "123456789012345", true},
		{"too short 10 digits", "1380013800", false},
		{"too long 16 digits", "1234567890123456", false},
		{"with letters", "13800abc8000", false},
		{"with special chars", "13800!38000", false},
		{"with dash and space", "138-001 38000", true},
		{"exact 11 boundary", "12345678901", true},
		{"exact 15 boundary", "123456789012345", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := svc.isValidPhone(tt.phone)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsValidEmail(t *testing.T) {
	svc := &StylistService{}
	tests := []struct {
		name     string
		email    string
		expected bool
	}{
		{"valid email", "user@example.com", true},
		{"no at sign", "userexample.com", false},
		{"starts with at", "@example.com", false},
		{"double at", "user@@example.com", false},
		{"no dot after at", "user@examplecom", false},
		{"dot at end", "user@example.", false},
		{"valid subdomain", "user@sub.example.com", true},
		{"short domain", "a@b.co", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := svc.isValidEmail(tt.email)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetDayOfWeek(t *testing.T) {
	svc := &StylistService{}
	tests := []struct {
		weekday  time.Weekday
		expected models.DayOfWeek
	}{
		{time.Monday, models.DayMonday},
		{time.Tuesday, models.DayTuesday},
		{time.Wednesday, models.DayWednesday},
		{time.Thursday, models.DayThursday},
		{time.Friday, models.DayFriday},
		{time.Saturday, models.DaySaturday},
		{time.Sunday, models.DaySunday},
	}

	for _, tt := range tests {
		t.Run(tt.weekday.String(), func(t *testing.T) {
			result := svc.getDayOfWeek(tt.weekday)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func getTestDate(weekday time.Weekday) time.Time {
	now := time.Now()
	for i := 0; i < 7; i++ {
		d := now.AddDate(0, 0, i)
		if d.Weekday() == weekday {
			return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		}
	}
	return now
}
