package handlers

import (
	"bytes"
	"encoding/json"
	"hair-salon-management/config"
	"hair-salon-management/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAppointmentHandler_Create(t *testing.T) {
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

	handler := NewAppointmentHandler()
	app := fiber.New()
	app.Post("/appointments", handler.Create)

	t.Run("成功创建预约", func(t *testing.T) {
		appointment := &models.Appointment{
			CustomerID:      customerID,
			StylistID:       stylistID,
			ServiceID:       serviceID,
			AppointmentDate: appointmentDate,
			StartTime:       "10:00",
			Notes:           "Test appointment",
		}

		body, _ := json.Marshal(appointment)
		req := httptest.NewRequest(http.MethodPost, "/appointments", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("失败 - 无效请求体", func(t *testing.T) {
		invalidBody := []byte(`invalid json`)
		req := httptest.NewRequest(http.MethodPost, "/appointments", bytes.NewReader(invalidBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 不存在的服务", func(t *testing.T) {
		appointment := &models.Appointment{
			CustomerID:      customerID,
			StylistID:       stylistID,
			ServiceID:       uuid.New(),
			AppointmentDate: appointmentDate,
			StartTime:       "11:00",
		}

		body, _ := json.Marshal(appointment)
		req := httptest.NewRequest(http.MethodPost, "/appointments", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

func TestAppointmentHandler_GetByID(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	appointmentID := uuid.New()
	stylistID := uuid.New()
	serviceID := uuid.New()
	customerID := uuid.New()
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

	handler := NewAppointmentHandler()
	app := fiber.New()
	app.Get("/appointments/:id", handler.GetByID)

	t.Run("成功获取预约", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/"+appointmentID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效ID格式", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/invalid-id", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 不存在的预约", func(t *testing.T) {
		nonExistentID := uuid.New()
		req := httptest.NewRequest(http.MethodGet, "/appointments/"+nonExistentID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestAppointmentHandler_GetByDate(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	appointmentID := uuid.New()
	stylistID := uuid.New()
	serviceID := uuid.New()
	customerID := uuid.New()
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

	handler := NewAppointmentHandler()
	app := fiber.New()
	app.Get("/appointments", handler.GetByDate)

	t.Run("成功获取日期预约", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments?date=2024-01-01", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 缺少日期参数", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效日期格式", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments?date=invalid-date", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestAppointmentHandler_UpdateStatus(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	appointmentID := uuid.New()
	stylistID := uuid.New()
	serviceID := uuid.New()
	customerID := uuid.New()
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

	handler := NewAppointmentHandler()
	app := fiber.New()
	app.Put("/appointments/:id/status", handler.UpdateStatus)

	t.Run("成功更新状态", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"status":        string(models.AppointmentStatusConfirmed),
			"useMembership": false,
		}

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPut, "/appointments/"+appointmentID.String()+"/status", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效ID", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"status": string(models.AppointmentStatusConfirmed),
		}

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPut, "/appointments/invalid-id/status", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效请求体", func(t *testing.T) {
		invalidBody := []byte(`invalid json`)
		req := httptest.NewRequest(http.MethodPut, "/appointments/"+appointmentID.String()+"/status", bytes.NewReader(invalidBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestAppointmentHandler_Delete(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	appointmentID := uuid.New()
	stylistID := uuid.New()
	serviceID := uuid.New()
	customerID := uuid.New()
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

	handler := NewAppointmentHandler()
	app := fiber.New()
	app.Delete("/appointments/:id", handler.Delete)

	t.Run("成功删除预约", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/appointments/"+appointmentID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("失败 - 无效ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/appointments/invalid-id", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestAppointmentHandler_GetAvailableStylists(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	serviceID := uuid.New()

	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Test Stylist",
		Phone:          "13800138000",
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

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)
	err = config.DB.Create(serviceModel).Error
	assert.NoError(t, err)

	handler := NewAppointmentHandler()
	app := fiber.New()
	app.Get("/appointments/available-stylists", handler.GetAvailableStylists)

	t.Run("成功获取可用发型师", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-stylists?serviceId="+serviceID.String()+"&date=2024-01-01&startTime=10:00", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效服务ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-stylists?serviceId=invalid-id&date=2024-01-01&startTime=10:00", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 缺少日期参数", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-stylists?serviceId="+serviceID.String()+"&startTime=10:00", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 缺少开始时间参数", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-stylists?serviceId="+serviceID.String()+"&date=2024-01-01", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效日期格式", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-stylists?serviceId="+serviceID.String()+"&date=invalid-date&startTime=10:00", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestAppointmentHandler_GetAllAvailableSlots(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	serviceID := uuid.New()

	stylist := &models.Stylist{
		ID:             stylistID,
		Name:           "Test Stylist",
		Phone:          "13800138000",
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

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)
	err = config.DB.Create(serviceModel).Error
	assert.NoError(t, err)

	handler := NewAppointmentHandler()
	app := fiber.New()
	app.Get("/appointments/available-slots", handler.GetAllAvailableSlots)

	t.Run("成功获取所有可用时段", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-slots?serviceId="+serviceID.String()+"&date=2024-01-01", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效服务ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-slots?serviceId=invalid-id&date=2024-01-01", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 缺少日期参数", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-slots?serviceId="+serviceID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效日期格式", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/appointments/available-slots?serviceId="+serviceID.String()+"&date=invalid-date", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}
