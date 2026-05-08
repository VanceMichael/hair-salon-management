package handlers

import (
	"bytes"
	"encoding/json"
	"hair-salon-management/config"
	"hair-salon-management/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestStylistHandler_SetSchedule(t *testing.T) {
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

	handler := NewStylistHandler()
	app := fiber.New()

	t.Run("成功设置排班", func(t *testing.T) {
		schedules := []models.Schedule{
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
		}

		body, _ := json.Marshal(schedules)
		req := httptest.NewRequest(http.MethodPut, "/stylists/"+stylistID.String()+"/schedule", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		app.Put("/stylists/:id/schedule", handler.SetSchedule)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效发型师ID", func(t *testing.T) {
		schedules := []models.Schedule{
			{
				DayOfWeek:    models.DayMonday,
				StartTime:    "09:00",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
		}

		body, _ := json.Marshal(schedules)
		req := httptest.NewRequest(http.MethodPut, "/stylists/invalid-id/schedule", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效请求体", func(t *testing.T) {
		invalidBody := []byte(`invalid json`)
		req := httptest.NewRequest(http.MethodPut, "/stylists/"+stylistID.String()+"/schedule", bytes.NewReader(invalidBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 不存在的发型师", func(t *testing.T) {
		nonExistentID := uuid.New()
		schedules := []models.Schedule{
			{
				DayOfWeek:    models.DayMonday,
				StartTime:    "09:00",
				EndTime:      "18:00",
				IsWorkingDay: true,
			},
		}

		body, _ := json.Marshal(schedules)
		req := httptest.NewRequest(http.MethodPut, "/stylists/"+nonExistentID.String()+"/schedule", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("失败 - 无效排班时间", func(t *testing.T) {
		schedules := []models.Schedule{
			{
				DayOfWeek:    models.DayMonday,
				StartTime:    "18:00",
				EndTime:      "09:00",
				IsWorkingDay: true,
			},
		}

		body, _ := json.Marshal(schedules)
		req := httptest.NewRequest(http.MethodPut, "/stylists/"+stylistID.String()+"/schedule", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

func TestStylistHandler_GetAvailableTimeSlots(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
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

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)

	handler := NewStylistHandler()
	app := fiber.New()
	app.Get("/stylists/:id/available-slots", handler.GetAvailableTimeSlots)

	t.Run("成功获取可用时段", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stylists/"+stylistID.String()+"/available-slots?date=2024-01-01&duration=60", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效发型师ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stylists/invalid-id/available-slots?date=2024-01-01&duration=60", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 缺少日期参数", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stylists/"+stylistID.String()+"/available-slots?duration=60", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效日期格式", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stylists/"+stylistID.String()+"/available-slots?date=invalid-date&duration=60", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 不存在的发型师", func(t *testing.T) {
		nonExistentID := uuid.New()
		req := httptest.NewRequest(http.MethodGet, "/stylists/"+nonExistentID.String()+"/available-slots?date=2024-01-01&duration=60", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

func TestStylistHandler_Create(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	handler := NewStylistHandler()
	app := fiber.New()
	app.Post("/stylists", handler.Create)

	t.Run("成功创建发型师", func(t *testing.T) {
		stylist := &models.Stylist{
			Name:  "New Stylist",
			Phone: "13900139000",
			Email: "stylist@test.com",
		}

		body, _ := json.Marshal(stylist)
		req := httptest.NewRequest(http.MethodPost, "/stylists", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("失败 - 无效请求体", func(t *testing.T) {
		invalidBody := []byte(`invalid json`)
		req := httptest.NewRequest(http.MethodPost, "/stylists", bytes.NewReader(invalidBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 缺少必填字段", func(t *testing.T) {
		stylist := &models.Stylist{
			Email: "stylist@test.com",
		}

		body, _ := json.Marshal(stylist)
		req := httptest.NewRequest(http.MethodPost, "/stylists", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

func TestStylistHandler_GetByID(t *testing.T) {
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

	handler := NewStylistHandler()
	app := fiber.New()
	app.Get("/stylists/:id", handler.GetByID)

	t.Run("成功获取发型师", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stylists/"+stylistID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效ID格式", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stylists/invalid-id", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 不存在的发型师", func(t *testing.T) {
		nonExistentID := uuid.New()
		req := httptest.NewRequest(http.MethodGet, "/stylists/"+nonExistentID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestStylistHandler_GetAll(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylist1 := &models.Stylist{
		ID:       uuid.New(),
		Name:     "Active Stylist",
		Phone:    "13800138001",
		IsActive: true,
	}

	stylist2 := &models.Stylist{
		ID:       uuid.New(),
		Name:     "Inactive Stylist",
		Phone:    "13800138002",
		IsActive: false,
	}

	err := config.DB.Create(stylist1).Error
	assert.NoError(t, err)
	err = config.DB.Create(stylist2).Error
	assert.NoError(t, err)

	handler := NewStylistHandler()
	app := fiber.New()
	app.Get("/stylists", handler.GetAll)

	t.Run("成功获取活跃发型师", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stylists?active=true", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("成功获取所有发型师", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stylists?active=false", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

func TestStylistHandler_Update(t *testing.T) {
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

	handler := NewStylistHandler()
	app := fiber.New()
	app.Put("/stylists/:id", handler.Update)

	t.Run("成功更新发型师", func(t *testing.T) {
		updates := map[string]interface{}{
			"name":        "Updated Stylist",
			"description": "Updated description",
		}

		body, _ := json.Marshal(updates)
		req := httptest.NewRequest(http.MethodPut, "/stylists/"+stylistID.String(), bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效ID", func(t *testing.T) {
		updates := map[string]interface{}{
			"name": "Updated Stylist",
		}

		body, _ := json.Marshal(updates)
		req := httptest.NewRequest(http.MethodPut, "/stylists/invalid-id", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效请求体", func(t *testing.T) {
		invalidBody := []byte(`invalid json`)
		req := httptest.NewRequest(http.MethodPut, "/stylists/"+stylistID.String(), bytes.NewReader(invalidBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 不存在的发型师", func(t *testing.T) {
		nonExistentID := uuid.New()
		updates := map[string]interface{}{
			"name": "Updated Stylist",
		}

		body, _ := json.Marshal(updates)
		req := httptest.NewRequest(http.MethodPut, "/stylists/"+nonExistentID.String(), bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestStylistHandler_Delete(t *testing.T) {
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

	handler := NewStylistHandler()
	app := fiber.New()
	app.Delete("/stylists/:id", handler.Delete)

	t.Run("成功删除发型师", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/stylists/"+stylistID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("失败 - 无效ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/stylists/invalid-id", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestStylistHandler_AddSkill(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	skillID := uuid.New()

	stylist := &models.Stylist{
		ID:    stylistID,
		Name:  "Test Stylist",
		Phone: "13800138000",
	}

	skill := &models.Skill{
		ID:       skillID,
		Name:     "Haircut",
		Category: models.ServiceCategoryWashCutBlow,
	}

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)
	err = config.DB.Create(skill).Error
	assert.NoError(t, err)

	handler := NewStylistHandler()
	app := fiber.New()
	app.Post("/stylists/:id/skills", handler.AddSkill)

	t.Run("成功添加技能", func(t *testing.T) {
		reqBody := map[string]uuid.UUID{
			"skillId": skillID,
		}

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/stylists/"+stylistID.String()+"/skills", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效发型师ID", func(t *testing.T) {
		reqBody := map[string]uuid.UUID{
			"skillId": skillID,
		}

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/stylists/invalid-id/skills", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效请求体", func(t *testing.T) {
		invalidBody := []byte(`invalid json`)
		req := httptest.NewRequest(http.MethodPost, "/stylists/"+stylistID.String()+"/skills", bytes.NewReader(invalidBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestStylistHandler_RemoveSkill(t *testing.T) {
	config.InitTestDB()
	defer config.CleanTestDB()

	stylistID := uuid.New()
	skillID := uuid.New()

	stylist := &models.Stylist{
		ID:    stylistID,
		Name:  "Test Stylist",
		Phone: "13800138000",
	}

	skill := &models.Skill{
		ID:       skillID,
		Name:     "Haircut",
		Category: models.ServiceCategoryWashCutBlow,
	}

	err := config.DB.Create(stylist).Error
	assert.NoError(t, err)
	err = config.DB.Create(skill).Error
	assert.NoError(t, err)

	handler := NewStylistHandler()
	app := fiber.New()
	app.Delete("/stylists/:id/skills/:skillId", handler.RemoveSkill)

	t.Run("成功移除技能", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/stylists/"+stylistID.String()+"/skills/"+skillID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("失败 - 无效发型师ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/stylists/invalid-id/skills/"+skillID.String(), nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("失败 - 无效技能ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/stylists/"+stylistID.String()+"/skills/invalid-id", nil)
		resp, err := app.Test(req, -1)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}
