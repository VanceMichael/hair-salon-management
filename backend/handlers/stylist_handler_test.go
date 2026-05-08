package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"hair-salon-management/models"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func setupStylistHandler(mockSvc *mockStylistService) *fiber.App {
	handler := NewStylistHandlerWithService(mockSvc)
	app := fiber.New()

	app.Post("/", handler.Create)
	app.Get("/all", handler.GetAll)
	app.Post("/:id/skills", handler.AddSkill)
	app.Delete("/:id/skills/:skillId", handler.RemoveSkill)
	app.Put("/:id/schedule", handler.SetSchedule)
	app.Get("/:id/slots", handler.GetAvailableTimeSlots)
	app.Post("/:id/portfolio", handler.AddPortfolioItem)
	app.Get("/:id/portfolio-items", handler.GetPortfolioItems)
	app.Delete("/:id/portfolio/:itemId", handler.DeletePortfolioItem)
	app.Get("/:id", handler.GetByID)
	app.Put("/:id", handler.Update)
	app.Delete("/:id", handler.Delete)

	return app
}

func TestStylistHandler_Create_Success(t *testing.T) {
	mockSvc := &mockStylistService{
		createFn: func(stylist *models.Stylist) error {
			stylist.ID = uuid.New()
			return nil
		},
	}
	app := setupStylistHandler(mockSvc)

	body, _ := json.Marshal(models.Stylist{Name: "Alice", Phone: "13800138000"})
	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)
}

func TestStylistHandler_Create_InvalidBody(t *testing.T) {
	mockSvc := &mockStylistService{
		createFn: func(stylist *models.Stylist) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("POST", "/", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_Create_ServiceError(t *testing.T) {
	mockSvc := &mockStylistService{
		createFn: func(stylist *models.Stylist) error {
			return errors.New("name is required")
		},
	}
	app := setupStylistHandler(mockSvc)

	body, _ := json.Marshal(models.Stylist{})
	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 500, resp.StatusCode)
}

func TestStylistHandler_GetByID_Success(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockStylistService{
		getByIDFn: func(uid uuid.UUID) (*models.Stylist, error) {
			return &models.Stylist{ID: id, Name: "Alice"}, nil
		},
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+id.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStylistHandler_GetByID_InvalidID(t *testing.T) {
	mockSvc := &mockStylistService{
		getByIDFn: func(uid uuid.UUID) (*models.Stylist, error) { return nil, nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_GetByID_NotFound(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockStylistService{
		getByIDFn: func(uid uuid.UUID) (*models.Stylist, error) { return nil, nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+id.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)
}

func TestStylistHandler_GetAll_Success(t *testing.T) {
	mockSvc := &mockStylistService{
		getAllFn: func(activeOnly bool) ([]models.Stylist, error) {
			return []models.Stylist{}, nil
		},
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/all", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStylistHandler_GetAll_ServiceError(t *testing.T) {
	mockSvc := &mockStylistService{
		getAllFn: func(activeOnly bool) ([]models.Stylist, error) {
			return nil, errors.New("db error")
		},
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/all", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 500, resp.StatusCode)
}

func TestStylistHandler_Update_Success(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockStylistService{
		getByIDFn: func(uid uuid.UUID) (*models.Stylist, error) {
			return &models.Stylist{ID: id, Name: "Alice"}, nil
		},
		updatePartialFn: func(uid uuid.UUID, updates map[string]interface{}) error {
			return nil
		},
	}
	app := setupStylistHandler(mockSvc)

	body, _ := json.Marshal(map[string]interface{}{"name": "Bob"})
	req := httptest.NewRequest("PUT", "/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStylistHandler_Update_InvalidID(t *testing.T) {
	mockSvc := &mockStylistService{
		getByIDFn: func(uid uuid.UUID) (*models.Stylist, error) { return nil, nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("PUT", "/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_Update_NotFound(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockStylistService{
		getByIDFn: func(uid uuid.UUID) (*models.Stylist, error) { return nil, nil },
	}
	app := setupStylistHandler(mockSvc)

	body, _ := json.Marshal(map[string]interface{}{"name": "Bob"})
	req := httptest.NewRequest("PUT", "/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)
}

func TestStylistHandler_Delete_Success(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockStylistService{
		deleteFn: func(uid uuid.UUID) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/"+id.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 204, resp.StatusCode)
}

func TestStylistHandler_Delete_InvalidID(t *testing.T) {
	mockSvc := &mockStylistService{
		deleteFn: func(uid uuid.UUID) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_AddSkill_Success(t *testing.T) {
	stylistID := uuid.New()
	skillID := uuid.New()
	mockSvc := &mockStylistService{
		addSkillFn: func(sid uuid.UUID, skid uuid.UUID) error {
			assert.Equal(t, stylistID, sid)
			assert.Equal(t, skillID, skid)
			return nil
		},
	}
	app := setupStylistHandler(mockSvc)

	body, _ := json.Marshal(map[string]interface{}{"skillId": skillID.String()})
	req := httptest.NewRequest("POST", "/"+stylistID.String()+"/skills", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStylistHandler_AddSkill_InvalidStylistID(t *testing.T) {
	mockSvc := &mockStylistService{
		addSkillFn: func(sid uuid.UUID, skid uuid.UUID) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	body, _ := json.Marshal(map[string]interface{}{"skillId": uuid.New().String()})
	req := httptest.NewRequest("POST", "/invalid/skills", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_RemoveSkill_Success(t *testing.T) {
	stylistID := uuid.New()
	skillID := uuid.New()
	mockSvc := &mockStylistService{
		removeSkillFn: func(sid uuid.UUID, skid uuid.UUID) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/"+stylistID.String()+"/skills/"+skillID.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStylistHandler_RemoveSkill_InvalidStylistID(t *testing.T) {
	skillID := uuid.New()
	mockSvc := &mockStylistService{
		removeSkillFn: func(sid uuid.UUID, skid uuid.UUID) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/invalid/skills/"+skillID.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_RemoveSkill_InvalidSkillID(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockStylistService{
		removeSkillFn: func(sid uuid.UUID, skid uuid.UUID) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/"+stylistID.String()+"/skills/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_SetSchedule_Success(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockStylistService{
		setScheduleFn: func(sid uuid.UUID, schedules []models.Schedule) error {
			return nil
		},
	}
	app := setupStylistHandler(mockSvc)

	schedules := []models.Schedule{
		{DayOfWeek: models.DayMonday, StartTime: "09:00", EndTime: "17:00", IsWorkingDay: true},
	}
	body, _ := json.Marshal(schedules)
	req := httptest.NewRequest("PUT", "/"+stylistID.String()+"/schedule", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStylistHandler_SetSchedule_InvalidStylistID(t *testing.T) {
	mockSvc := &mockStylistService{
		setScheduleFn: func(sid uuid.UUID, schedules []models.Schedule) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	body, _ := json.Marshal([]models.Schedule{})
	req := httptest.NewRequest("PUT", "/invalid/schedule", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_SetSchedule_InvalidBody(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockStylistService{
		setScheduleFn: func(sid uuid.UUID, schedules []models.Schedule) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("PUT", "/"+stylistID.String()+"/schedule", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_GetAvailableTimeSlots_Success(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockStylistService{
		getAvailableTimeSlotsFn: func(sid uuid.UUID, date time.Time, duration int) ([]string, error) {
			return []string{"09:00", "09:30"}, nil
		},
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+stylistID.String()+"/slots?date=2024-01-15&duration=60", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStylistHandler_GetAvailableTimeSlots_InvalidStylistID(t *testing.T) {
	mockSvc := &mockStylistService{
		getAvailableTimeSlotsFn: func(sid uuid.UUID, date time.Time, duration int) ([]string, error) { return nil, nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/invalid/slots?date=2024-01-15", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_GetAvailableTimeSlots_MissingDate(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockStylistService{
		getAvailableTimeSlotsFn: func(sid uuid.UUID, date time.Time, duration int) ([]string, error) { return nil, nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+stylistID.String()+"/slots", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_GetAvailableTimeSlots_InvalidDateFormat(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockStylistService{
		getAvailableTimeSlotsFn: func(sid uuid.UUID, date time.Time, duration int) ([]string, error) { return nil, nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+stylistID.String()+"/slots?date=invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestStylistHandler_AddPortfolioItem_Success(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockStylistService{
		addPortfolioItemFn: func(sid uuid.UUID, item *models.PortfolioItem) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	body, _ := json.Marshal(models.PortfolioItem{Title: "Work 1", ImageURL: "http://example.com/img.jpg"})
	req := httptest.NewRequest("POST", "/"+stylistID.String()+"/portfolio", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)
}

func TestStylistHandler_GetPortfolioItems_Success(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockStylistService{
		getPortfolioItemsFn: func(sid uuid.UUID) ([]models.PortfolioItem, error) {
			return []models.PortfolioItem{}, nil
		},
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+stylistID.String()+"/portfolio-items", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStylistHandler_DeletePortfolioItem_Success(t *testing.T) {
	stylistID := uuid.New()
	itemID := uuid.New()
	mockSvc := &mockStylistService{
		deletePortfolioItemFn: func(sid uuid.UUID, iid uuid.UUID) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/"+stylistID.String()+"/portfolio/"+itemID.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 204, resp.StatusCode)
}

func TestStylistHandler_DeletePortfolioItem_InvalidIDs(t *testing.T) {
	mockSvc := &mockStylistService{
		deletePortfolioItemFn: func(sid uuid.UUID, iid uuid.UUID) error { return nil },
	}
	app := setupStylistHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/invalid/portfolio/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}
