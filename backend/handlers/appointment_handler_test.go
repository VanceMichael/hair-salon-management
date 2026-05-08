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

func setupAppointmentHandler(mockSvc *mockAppointmentService) *fiber.App {
	handler := NewAppointmentHandlerWithService(mockSvc)
	app := fiber.New()

	app.Post("/", handler.Create)
	app.Get("/date", handler.GetByDate)
	app.Get("/available-stylists", handler.GetAvailableStylists)
	app.Get("/available-slots", handler.GetAllAvailableSlots)
	app.Get("/stylist/:stylistId", handler.GetByStylist)
	app.Get("/customer/:customerId", handler.GetByCustomer)
	app.Get("/:id", handler.GetByID)
	app.Put("/:id/status", handler.UpdateStatus)
	app.Put("/:id", handler.Update)
	app.Delete("/:id", handler.Delete)

	return app
}

func TestAppointmentHandler_Create_Success(t *testing.T) {
	mockSvc := &mockAppointmentService{
		createFn: func(appointment *models.Appointment) error {
			appointment.ID = uuid.New()
			return nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	body, _ := json.Marshal(models.Appointment{
		CustomerID: uuid.New(),
		StylistID:  uuid.New(),
		ServiceID:  uuid.New(),
		StartTime:  "09:00",
	})
	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)
}

func TestAppointmentHandler_Create_InvalidBody(t *testing.T) {
	mockSvc := &mockAppointmentService{
		createFn: func(appointment *models.Appointment) error { return nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("POST", "/", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_Create_ServiceError(t *testing.T) {
	mockSvc := &mockAppointmentService{
		createFn: func(appointment *models.Appointment) error {
			return errors.New("service error")
		},
	}
	app := setupAppointmentHandler(mockSvc)

	body, _ := json.Marshal(models.Appointment{StartTime: "09:00"})
	req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 500, resp.StatusCode)
}

func TestAppointmentHandler_GetByID_Success(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		getByIDFn: func(uid uuid.UUID) (*models.Appointment, error) {
			assert.Equal(t, id, uid)
			return &models.Appointment{ID: id}, nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+id.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAppointmentHandler_GetByID_InvalidID(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getByIDFn: func(uid uuid.UUID) (*models.Appointment, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/invalid-uuid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetByID_NotFound(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		getByIDFn: func(uid uuid.UUID) (*models.Appointment, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+id.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)
}

func TestAppointmentHandler_GetByID_ServiceError(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		getByIDFn: func(uid uuid.UUID) (*models.Appointment, error) {
			return nil, errors.New("db error")
		},
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/"+id.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 500, resp.StatusCode)
}

func TestAppointmentHandler_GetByDate_Success(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getByDateFn: func(date time.Time) ([]models.Appointment, error) {
			return []models.Appointment{}, nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/date?date=2024-01-15", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAppointmentHandler_GetByDate_MissingDate(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getByDateFn: func(date time.Time) ([]models.Appointment, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/date", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetByDate_InvalidFormat(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getByDateFn: func(date time.Time) ([]models.Appointment, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/date?date=not-a-date", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetByStylist_Success(t *testing.T) {
	stylistID := uuid.New()
	mockSvc := &mockAppointmentService{
		getByStylistFn: func(sid uuid.UUID, start, end time.Time) ([]models.Appointment, error) {
			assert.Equal(t, stylistID, sid)
			return []models.Appointment{}, nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/stylist/"+stylistID.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAppointmentHandler_GetByStylist_InvalidID(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getByStylistFn: func(sid uuid.UUID, start, end time.Time) ([]models.Appointment, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/stylist/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetByCustomer_Success(t *testing.T) {
	customerID := uuid.New()
	mockSvc := &mockAppointmentService{
		getByCustomerFn: func(cid uuid.UUID) ([]models.Appointment, error) {
			return []models.Appointment{}, nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/customer/"+customerID.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAppointmentHandler_GetByCustomer_InvalidID(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getByCustomerFn: func(cid uuid.UUID) ([]models.Appointment, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/customer/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_UpdateStatus_Success(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		updateStatusFn: func(uid uuid.UUID, status models.AppointmentStatus, useMembership bool, cardID *uuid.UUID) error {
			return nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	body, _ := json.Marshal(map[string]interface{}{
		"status":        "confirmed",
		"useMembership": false,
	})
	req := httptest.NewRequest("PUT", "/"+id.String()+"/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAppointmentHandler_UpdateStatus_InvalidID(t *testing.T) {
	mockSvc := &mockAppointmentService{
		updateStatusFn: func(uid uuid.UUID, status models.AppointmentStatus, useMembership bool, cardID *uuid.UUID) error { return nil },
	}
	app := setupAppointmentHandler(mockSvc)

	body, _ := json.Marshal(map[string]interface{}{"status": "confirmed"})
	req := httptest.NewRequest("PUT", "/invalid/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_UpdateStatus_InvalidBody(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		updateStatusFn: func(uid uuid.UUID, status models.AppointmentStatus, useMembership bool, cardID *uuid.UUID) error { return nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("PUT", "/"+id.String()+"/status", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_UpdateStatus_ServiceError(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		updateStatusFn: func(uid uuid.UUID, status models.AppointmentStatus, useMembership bool, cardID *uuid.UUID) error {
			return errors.New("db error")
		},
	}
	app := setupAppointmentHandler(mockSvc)

	body, _ := json.Marshal(map[string]interface{}{"status": "confirmed"})
	req := httptest.NewRequest("PUT", "/"+id.String()+"/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 500, resp.StatusCode)
}

func TestAppointmentHandler_Update_Success(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		getByIDFn: func(uid uuid.UUID) (*models.Appointment, error) {
			return &models.Appointment{ID: id}, nil
		},
		updateFn: func(appointment *models.Appointment) error {
			return nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	body, _ := json.Marshal(models.Appointment{StartTime: "10:00"})
	req := httptest.NewRequest("PUT", "/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAppointmentHandler_Update_InvalidID(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getByIDFn: func(uid uuid.UUID) (*models.Appointment, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("PUT", "/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_Update_NotFound(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		getByIDFn: func(uid uuid.UUID) (*models.Appointment, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	body, _ := json.Marshal(models.Appointment{StartTime: "10:00"})
	req := httptest.NewRequest("PUT", "/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)
}

func TestAppointmentHandler_Delete_Success(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		deleteFn: func(uid uuid.UUID) error { return nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/"+id.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 204, resp.StatusCode)
}

func TestAppointmentHandler_Delete_InvalidID(t *testing.T) {
	mockSvc := &mockAppointmentService{
		deleteFn: func(uid uuid.UUID) error { return nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/invalid", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_Delete_ServiceError(t *testing.T) {
	id := uuid.New()
	mockSvc := &mockAppointmentService{
		deleteFn: func(uid uuid.UUID) error { return errors.New("db error") },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/"+id.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 500, resp.StatusCode)
}

func TestAppointmentHandler_GetAvailableStylists_Success(t *testing.T) {
	serviceID := uuid.New()
	mockSvc := &mockAppointmentService{
		getAvailableStylistsFn: func(sid uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error) {
			return []models.Stylist{}, nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/available-stylists?serviceId="+serviceID.String()+"&date=2024-01-15&startTime=09:00", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAppointmentHandler_GetAvailableStylists_InvalidServiceID(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getAvailableStylistsFn: func(sid uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/available-stylists?serviceId=invalid&date=2024-01-15&startTime=09:00", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetAvailableStylists_MissingDate(t *testing.T) {
	serviceID := uuid.New()
	mockSvc := &mockAppointmentService{
		getAvailableStylistsFn: func(sid uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/available-stylists?serviceId="+serviceID.String()+"&startTime=09:00", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetAvailableStylists_MissingStartTime(t *testing.T) {
	serviceID := uuid.New()
	mockSvc := &mockAppointmentService{
		getAvailableStylistsFn: func(sid uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/available-stylists?serviceId="+serviceID.String()+"&date=2024-01-15", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetAvailableStylists_InvalidDateFormat(t *testing.T) {
	serviceID := uuid.New()
	mockSvc := &mockAppointmentService{
		getAvailableStylistsFn: func(sid uuid.UUID, date time.Time, startTime string) ([]models.Stylist, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/available-stylists?serviceId="+serviceID.String()+"&date=invalid&startTime=09:00", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetAllAvailableSlots_Success(t *testing.T) {
	serviceID := uuid.New()
	mockSvc := &mockAppointmentService{
		getAllAvailableSlotsFn: func(date time.Time, sid uuid.UUID) (map[uuid.UUID][]string, error) {
			return map[uuid.UUID][]string{}, nil
		},
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/available-slots?serviceId="+serviceID.String()+"&date=2024-01-15", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAppointmentHandler_GetAllAvailableSlots_InvalidServiceID(t *testing.T) {
	mockSvc := &mockAppointmentService{
		getAllAvailableSlotsFn: func(date time.Time, sid uuid.UUID) (map[uuid.UUID][]string, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/available-slots?serviceId=invalid&date=2024-01-15", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppointmentHandler_GetAllAvailableSlots_MissingDate(t *testing.T) {
	serviceID := uuid.New()
	mockSvc := &mockAppointmentService{
		getAllAvailableSlotsFn: func(date time.Time, sid uuid.UUID) (map[uuid.UUID][]string, error) { return nil, nil },
	}
	app := setupAppointmentHandler(mockSvc)

	req := httptest.NewRequest("GET", "/available-slots?serviceId="+serviceID.String(), nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}
