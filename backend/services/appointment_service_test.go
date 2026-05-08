package services

import (
	"hair-salon-management/config"
	"hair-salon-management/models"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAppointmentService_CalculateEndTime(t *testing.T) {
	tests := []struct {
		name            string
		startTime       string
		durationMinutes int
		wantEndTime     string
		wantErr         bool
	}{
		{
			name:            "正常情况 09:00 + 60分钟",
			startTime:       "09:00",
			durationMinutes: 60,
			wantEndTime:     "10:00",
			wantErr:         false,
		},
		{
			name:            "跨小时 09:30 + 45分钟",
			startTime:       "09:30",
			durationMinutes: 45,
			wantEndTime:     "10:15",
			wantErr:         false,
		},
		{
			name:            "长时间 10:00 + 120分钟",
			startTime:       "10:00",
			durationMinutes: 120,
			wantEndTime:     "12:00",
			wantErr:         false,
		},
		{
			name:            "无效时间格式",
			startTime:       "0900",
			durationMinutes: 60,
			wantEndTime:     "",
			wantErr:         true,
		},
		{
			name:            "零时长",
			startTime:       "09:00",
			durationMinutes: 0,
			wantEndTime:     "09:00",
			wantErr:         false,
		},
	}

	service := NewAppointmentService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endTime, err := service.calculateEndTime(tt.startTime, tt.durationMinutes)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantEndTime, endTime)
			}
		})
	}
}

func TestAppointmentService_CheckTimeConflict(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	appointmentDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	existingAppointment := &models.Appointment{
		ID:              uuid.New(),
		StylistID:       stylistID,
		AppointmentDate: appointmentDate,
		StartTime:       "10:00",
		EndTime:         "11:00",
		Status:          models.AppointmentStatusConfirmed,
	}

	err := config.DB.Create(existingAppointment).Error
	assert.NoError(t, err)

	tests := []struct {
		name        string
		appointment *models.Appointment
		want        bool
	}{
		{
			name: "完全不冲突 09:00-10:00",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				StylistID:       stylistID,
				AppointmentDate: appointmentDate,
				StartTime:       "09:00",
				EndTime:         "10:00",
				Status:          models.AppointmentStatusPending,
			},
			want: false,
		},
		{
			name: "完全冲突 10:00-11:00",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				StylistID:       stylistID,
				AppointmentDate: appointmentDate,
				StartTime:       "10:00",
				EndTime:         "11:00",
				Status:          models.AppointmentStatusPending,
			},
			want: true,
		},
		{
			name: "部分冲突 10:30-11:30",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				StylistID:       stylistID,
				AppointmentDate: appointmentDate,
				StartTime:       "10:30",
				EndTime:         "11:30",
				Status:          models.AppointmentStatusPending,
			},
			want: true,
		},
		{
			name: "包含冲突 09:30-11:30",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				StylistID:       stylistID,
				AppointmentDate: appointmentDate,
				StartTime:       "09:30",
				EndTime:         "11:30",
				Status:          models.AppointmentStatusPending,
			},
			want: true,
		},
		{
			name: "完全不冲突 11:00-12:00",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				StylistID:       stylistID,
				AppointmentDate: appointmentDate,
				StartTime:       "11:00",
				EndTime:         "12:00",
				Status:          models.AppointmentStatusPending,
			},
			want: false,
		},
		{
			name: "不同发型师 10:00-11:00",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				StylistID:       uuid.New(),
				AppointmentDate: appointmentDate,
				StartTime:       "10:00",
				EndTime:         "11:00",
				Status:          models.AppointmentStatusPending,
			},
			want: false,
		},
		{
			name: "不同日期 10:00-11:00",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				StylistID:       stylistID,
				AppointmentDate: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
				StartTime:       "10:00",
				EndTime:         "11:00",
				Status:          models.AppointmentStatusPending,
			},
			want: false,
		},
	}

	service := NewAppointmentService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasConflict, err := service.checkTimeConflict(tt.appointment)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, hasConflict)
		})
	}
}

func TestAppointmentService_Create(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	serviceID := uuid.New()
	customerID := uuid.New()
	appointmentDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Test Stylist",
		Phone:          "13800138000",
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
		},
	}

	serviceModel := &models.Service{
		ID:       serviceID,
		Name:     "Haircut",
		Category: models.ServiceCategoryWashCutBlow,
		Price:    100,
		Duration: 60,
		IsActive: true,
	}

	customer := &models.Customer{
		ID:    customerID,
		Name:  "Test Customer",
		Phone: "13900139000",
	}

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)
	err = config.DB.Create(serviceModel).Error
	assert.NoError(t, err)
	err = config.DB.Create(customer).Error
	assert.NoError(t, err)

	tests := []struct {
		name        string
		appointment *models.Appointment
		wantErr     bool
	}{
		{
			name: "正常创建预约",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				CustomerID:      customerID,
				StylistID:       stylistID,
				ServiceID:       serviceID,
				AppointmentDate: appointmentDate,
				StartTime:       "10:00",
				Status:          models.AppointmentStatusPending,
			},
			wantErr: false,
		},
		{
			name: "不存在的服务",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				CustomerID:      customerID,
				StylistID:       stylistID,
				ServiceID:       uuid.New(),
				AppointmentDate: appointmentDate,
				StartTime:       "11:00",
				Status:          models.AppointmentStatusPending,
			},
			wantErr: true,
		},
		{
			name: "非工作时间",
			appointment: &models.Appointment{
				ID:              uuid.New(),
				CustomerID:      customerID,
				StylistID:       stylistID,
				ServiceID:       serviceID,
				AppointmentDate: appointmentDate,
				StartTime:       "08:00",
				Status:          models.AppointmentStatusPending,
			},
			wantErr: true,
		},
	}

	service := NewAppointmentService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.Create(tt.appointment)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, tt.appointment.EndTime)
				assert.Equal(t, 100.0, tt.appointment.TotalPrice)
				assert.Equal(t, models.AppointmentStatusPending, tt.appointment.Status)
			}
		})
	}
}

func TestAppointmentService_GetAvailableStylists(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylist1ID := uuid.New()
	stylist2ID := uuid.New()
	serviceID := uuid.New()
	appointmentDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	stylist1 := &models.Stylist{
		ID:             stylist1ID,
		Name:           "Stylist 1",
		Phone:          "13800138001",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
		Schedules: []models.Schedule{
			{
				ID:           uuid.New(),
				StylistID:    stylist1ID,
				DayOfWeek:    models.DayMonday,
				StartTime:    "09:00",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
		},
	}

	stylist2 := &models.Stylist{
		ID:             stylist2ID,
		Name:           "Stylist 2",
		Phone:          "13800138002",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
		Schedules: []models.Schedule{
			{
				ID:           uuid.New(),
				StylistID:    stylist2ID,
				DayOfWeek:    models.DayMonday,
				StartTime:    "09:00",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
		},
	}

	serviceModel := &models.Service{
		ID:       serviceID,
		Name:     "Haircut",
		Category: models.ServiceCategoryWashCutBlow,
		Price:    100,
		Duration: 60,
		IsActive: true,
	}

	bookedAppointment := &models.Appointment{
		ID:              uuid.New(),
		StylistID:       stylist1ID,
		ServiceID:       serviceID,
		AppointmentDate: appointmentDate,
		StartTime:       "10:00",
		EndTime:         "11:00",
		Status:          models.AppointmentStatusConfirmed,
	}

	err := config.DB.Create(stylist1).Error
	assert.NoError(t, err)
	err = config.DB.Create(stylist2).Error
	assert.NoError(t, err)
	err = config.DB.Create(serviceModel).Error
	assert.NoError(t, err)
	err = config.DB.Create(bookedAppointment).Error
	assert.NoError(t, err)

	tests := []struct {
		name       string
		serviceID  uuid.UUID
		date       time.Time
		startTime  string
		wantCount  int
		wantErr    bool
	}{
		{
			name:      "10:00 只有 stylist2 可用",
			serviceID: serviceID,
			date:      appointmentDate,
			startTime: "10:00",
			wantCount: 1,
			wantErr:   false,
		},
		{
			name:      "11:00 两个都可用",
			serviceID: serviceID,
			date:      appointmentDate,
			startTime: "11:00",
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "不存在的服务",
			serviceID: uuid.New(),
			date:      appointmentDate,
			startTime: "10:00",
			wantCount: 0,
			wantErr:   true,
		},
		{
			name:      "非工作时间",
			serviceID: serviceID,
			date:      appointmentDate,
			startTime: "08:00",
			wantCount: 0,
			wantErr:   false,
		},
	}

	service := NewAppointmentService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stylists, err := service.GetAvailableStylists(tt.serviceID, tt.date, tt.startTime)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantCount, len(stylists))
			}
		})
	}
}

func TestAppointmentService_GetAllAvailableSlots(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylist1ID := uuid.New()
	serviceID := uuid.New()
	appointmentDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	stylist1 := &models.Stylist{
		ID:             stylist1ID,
		Name:           "Stylist 1",
		Phone:          "13800138001",
		IsActive:       true,
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
		Schedules: []models.Schedule{
			{
				ID:           uuid.New(),
				StylistID:    stylist1ID,
				DayOfWeek:    models.DayMonday,
				StartTime:    "09:00",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
		},
	}

	serviceModel := &models.Service{
		ID:       serviceID,
		Name:     "Haircut",
		Category: models.ServiceCategoryWashCutBlow,
		Price:    100,
		Duration: 60,
		IsActive: true,
	}

	err := config.DB.Create(stylist1).Error
	assert.NoError(t, err)
	err = config.DB.Create(serviceModel).Error
	assert.NoError(t, err)

	tests := []struct {
		name      string
		date      time.Time
		serviceID uuid.UUID
		wantErr   bool
	}{
		{
			name:      "正常获取可用时段",
			date:      appointmentDate,
			serviceID: serviceID,
			wantErr:   false,
		},
		{
			name:      "不存在的服务",
			date:      appointmentDate,
			serviceID: uuid.New(),
			wantErr:   true,
		},
	}

	service := NewAppointmentService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slots, err := service.GetAllAvailableSlots(tt.date, tt.serviceID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, slots)
			}
		})
	}
}

func TestAppointmentService_UpdateStatus(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	serviceID := uuid.New()
	customerID := uuid.New()
	appointmentID := uuid.New()
	appointmentDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	stylist := &models.Stylist{
		ID:    stylistID,
		Name:  "Test Stylist",
		Phone: "13800138000",
	}

	serviceModel := &models.Service{
		ID:       serviceID,
		Name:     "Haircut",
		Category: models.ServiceCategoryWashCutBlow,
		Price:    100,
		Duration: 60,
		IsActive: true,
	}

	customer := &models.Customer{
		ID:    customerID,
		Name:  "Test Customer",
		Phone: "13900139000",
	}

	appointment := &models.Appointment{
		ID:              appointmentID,
		CustomerID:      customerID,
		StylistID:       stylistID,
		ServiceID:       serviceID,
		AppointmentDate: appointmentDate,
		StartTime:       "10:00",
		EndTime:         "11:00",
		TotalPrice:      100,
		Status:          models.AppointmentStatusPending,
	}

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)
	err = config.DB.Create(serviceModel).Error
	assert.NoError(t, err)
	err = config.DB.Create(customer).Error
	assert.NoError(t, err)
	err = config.DB.Create(appointment).Error
	assert.NoError(t, err)

	tests := []struct {
		name          string
		appointmentID uuid.UUID
		status        models.AppointmentStatus
		useMembership bool
		cardID        *uuid.UUID
		wantErr       bool
	}{
		{
			name:          "更新为已确认",
			appointmentID: appointmentID,
			status:        models.AppointmentStatusConfirmed,
			useMembership: false,
			cardID:        nil,
			wantErr:       false,
		},
		{
			name:          "更新为已取消",
			appointmentID: appointmentID,
			status:        models.AppointmentStatusCancelled,
			useMembership: false,
			cardID:        nil,
			wantErr:       false,
		},
		{
			name:          "不存在的预约",
			appointmentID: uuid.New(),
			status:        models.AppointmentStatusConfirmed,
			useMembership: false,
			cardID:        nil,
			wantErr:       true,
		},
	}

	service := NewAppointmentService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.UpdateStatus(tt.appointmentID, tt.status, tt.useMembership, tt.cardID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
