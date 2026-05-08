package services

import (
	"hair-salon-management/config"
	"hair-salon-management/models"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestStylistService_TimeToMinutes(t *testing.T) {
	tests := []struct {
		name     string
		timeStr  string
		want     int
		wantErr  bool
	}{
		{
			name:    "正常时间 09:00",
			timeStr: "09:00",
			want:    540,
			wantErr: false,
		},
		{
			name:    "正常时间 17:30",
			timeStr: "17:30",
			want:    1050,
			wantErr: false,
		},
		{
			name:    "午夜 00:00",
			timeStr: "00:00",
			want:    0,
			wantErr: false,
		},
		{
			name:    "无效格式 缺少冒号",
			timeStr: "0900",
			want:    0,
			wantErr: true,
		},
		{
			name:    "无效格式 非数字",
			timeStr: "abc:def",
			want:    0,
			wantErr: true,
		},
	}

	service := NewStylistService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.timeToMinutes(tt.timeStr)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestStylistService_MinutesToTime(t *testing.T) {
	tests := []struct {
		name    string
		minutes int
		want    string
	}{
		{
			name:    "540分钟 -> 09:00",
			minutes: 540,
			want:    "09:00",
		},
		{
			name:    "1050分钟 -> 17:30",
			minutes: 1050,
			want:    "17:30",
		},
		{
			name:    "0分钟 -> 00:00",
			minutes: 0,
			want:    "00:00",
		},
		{
			name:    "1440分钟 -> 24:00",
			minutes: 1440,
			want:    "24:00",
		},
		{
			name:    "61分钟 -> 01:01",
			minutes: 61,
			want:    "01:01",
		},
	}

	service := NewStylistService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.minutesToTime(tt.minutes)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStylistService_ValidateSchedule(t *testing.T) {
	tests := []struct {
		name     string
		schedule *models.Schedule
		wantErr  bool
	}{
		{
			name: "正常排班 09:00-18:00",
			schedule: &models.Schedule{
				StartTime:    "09:00",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
			wantErr: false,
		},
		{
			name: "开始时间等于结束时间",
			schedule: &models.Schedule{
				StartTime:    "09:00",
				EndTime:      "09:00",
				IsWorkingDay: true,
			},
			wantErr: true,
		},
		{
			name: "开始时间晚于结束时间",
			schedule: &models.Schedule{
				StartTime:    "18:00",
				EndTime:      "09:00",
				IsWorkingDay: true,
			},
			wantErr: true,
		},
		{
			name: "超过24小时",
			schedule: &models.Schedule{
				StartTime:    "00:00",
				EndTime:      "25:00",
				IsWorkingDay: true,
			},
			wantErr: true,
		},
		{
			name: "无效时间格式",
			schedule: &models.Schedule{
				StartTime:    "0900",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
			wantErr: true,
		},
	}

	service := NewStylistService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.validateSchedule(tt.schedule)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestStylistService_CheckWorkingHours(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Test Stylist",
		Phone:          "13800138000",
		MaxDailyHours:  9,
		MaxWeeklyHours: 40,
	}

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	err = config.DB.Exec(`INSERT INTO schedules (id, stylist_id, day_of_week, start_time, end_time, is_working_day) VALUES (?, ?, ?, ?, ?, ?)`,
		uuid.New().String(), stylistID.String(), models.DayMonday, "09:00", "18:00", 1).Error
	assert.NoError(t, err)

	err = config.DB.Exec(`INSERT INTO schedules (id, stylist_id, day_of_week, start_time, end_time, is_working_day) VALUES (?, ?, ?, ?, ?, ?)`,
		uuid.New().String(), stylistID.String(), models.DaySunday, "09:00", "18:00", 0).Error
	assert.NoError(t, err)

	monday := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	sunday := time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		stylistID uuid.UUID
		date      time.Time
		startTime string
		endTime   string
		want      bool
		wantErr   bool
	}{
		{
			name:      "工作日正常时间",
			stylistID: stylistID,
			date:      monday,
			startTime: "10:00",
			endTime:   "11:00",
			want:      true,
			wantErr:   false,
		},
		{
			name:      "开始时间早于排班开始时间",
			stylistID: stylistID,
			date:      monday,
			startTime: "08:00",
			endTime:   "09:00",
			want:      false,
			wantErr:   false,
		},
		{
			name:      "结束时间晚于排班结束时间",
			stylistID: stylistID,
			date:      monday,
			startTime: "17:00",
			endTime:   "19:00",
			want:      false,
			wantErr:   false,
		},
		{
			name:      "非工作日",
			stylistID: stylistID,
			date:      sunday,
			startTime: "10:00",
			endTime:   "11:00",
			want:      false,
			wantErr:   false,
		},
		{
			name:      "完全在排班时间内",
			stylistID: stylistID,
			date:      monday,
			startTime: "09:00",
			endTime:   "18:00",
			want:      true,
			wantErr:   false,
		},
		{
			name:      "不存在的发型师",
			stylistID: uuid.New(),
			date:      monday,
			startTime: "10:00",
			endTime:   "11:00",
			want:      false,
			wantErr:   true,
		},
	}

	service := NewStylistService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.CheckWorkingHours(tt.stylistID, tt.date, tt.startTime, tt.endTime)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestStylistService_CheckWorkingHours_Weekend(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Test Stylist",
		Phone:          "13800138000",
		MaxDailyHours:  9,
		MaxWeeklyHours: 40,
	}

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	err = config.DB.Exec(`INSERT INTO schedules (id, stylist_id, day_of_week, start_time, end_time, is_working_day) VALUES (?, ?, ?, ?, ?, ?)`,
		uuid.New().String(), stylistID.String(), models.DaySunday, "09:00", "18:00", 0).Error
	assert.NoError(t, err)

	sunday := time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC)

	service := NewStylistService()
	got, err := service.CheckWorkingHours(stylistID, sunday, "10:00", "11:00")
	assert.NoError(t, err)
	assert.Equal(t, false, got)
}

func TestStylistService_GetAvailableTimeSlots(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Test Stylist",
		Phone:          "13800138000",
		MaxDailyHours:  8,
		MaxWeeklyHours: 40,
	}

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	schedule := models.Schedule{
		ID:           uuid.New(),
		StylistID:    stylistID,
		DayOfWeek:    models.DayMonday,
		StartTime:    "09:00",
		EndTime:      "18:00",
		IsWorkingDay: true,
	}
	err = config.DB.Create(&schedule).Error
	assert.NoError(t, err)

	monday := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	sunday := time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		stylistID  uuid.UUID
		date       time.Time
		duration   int
		wantSlots  int
		wantErr    bool
	}{
		{
			name:      "工作日60分钟预约",
			stylistID: stylistID,
			date:      monday,
			duration:  60,
			wantSlots: 17,
			wantErr:   false,
		},
		{
			name:      "工作日30分钟预约",
			stylistID: stylistID,
			date:      monday,
			duration:  30,
			wantSlots: 18,
			wantErr:   false,
		},
		{
			name:      "非工作日",
			stylistID: stylistID,
			date:      sunday,
			duration:  60,
			wantSlots: 0,
			wantErr:   false,
		},
		{
			name:      "不存在的发型师",
			stylistID: uuid.New(),
			date:      monday,
			duration:  60,
			wantSlots: 0,
			wantErr:   true,
		},
		{
			name:      "超过排班时间的预约",
			stylistID: stylistID,
			date:      monday,
			duration:  540,
			wantSlots: 1,
			wantErr:   false,
		},
	}

	service := NewStylistService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slots, err := service.GetAvailableTimeSlots(tt.stylistID, tt.date, tt.duration)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantSlots, len(slots))
			}
		})
	}
}

func TestStylistService_SetSchedule(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	stylist := &models.Stylist{
		ID:    stylistID,
		Name:  "Test Stylist",
		Phone: "13800138000",
	}

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	tests := []struct {
		name      string
		stylistID uuid.UUID
		schedules []models.Schedule
		wantErr   bool
	}{
		{
			name:      "设置正常排班",
			stylistID: stylistID,
			schedules: []models.Schedule{
				{
					DayOfWeek:    models.DayMonday,
					StartTime:    "09:00",
					EndTime:      "18:00",
					IsWorkingDay: true,
				},
				{
					DayOfWeek:    models.DayTuesday,
					StartTime:    "09:00",
					EndTime:      "18:00",
					IsWorkingDay: true,
				},
			},
			wantErr: false,
		},
		{
			name:      "无效排班",
			stylistID: stylistID,
			schedules: []models.Schedule{
				{
					DayOfWeek:    models.DayMonday,
					StartTime:    "18:00",
					EndTime:      "09:00",
					IsWorkingDay: true,
				},
			},
			wantErr: true,
		},
		{
			name:      "空排班",
			stylistID: stylistID,
			schedules: []models.Schedule{},
			wantErr:   false,
		},
		{
			name:      "不存在的发型师",
			stylistID: uuid.New(),
			schedules: []models.Schedule{
				{
					DayOfWeek:    models.DayMonday,
					StartTime:    "09:00",
					EndTime:      "18:00",
					IsWorkingDay: true,
				},
			},
			wantErr: true,
		},
		{
			name:      "设置周末排班",
			stylistID: stylistID,
			schedules: []models.Schedule{
				{
					DayOfWeek:    models.DaySaturday,
					StartTime:    "10:00",
					EndTime:      "17:00",
					IsWorkingDay: true,
				},
				{
					DayOfWeek:    models.DaySunday,
					StartTime:    "10:00",
					EndTime:      "17:00",
					IsWorkingDay: false,
				},
			},
			wantErr: false,
		},
	}

	service := NewStylistService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.SetSchedule(tt.stylistID, tt.schedules)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
