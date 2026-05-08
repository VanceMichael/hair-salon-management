package handlers

import (
	"hair-salon-management/models"
	"hair-salon-management/services"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AppointmentHandler struct {
	service AppointmentService
}

func NewAppointmentHandler() *AppointmentHandler {
	return &AppointmentHandler{
		service: services.NewAppointmentService(),
	}
}

func NewAppointmentHandlerWithService(svc AppointmentService) *AppointmentHandler {
	return &AppointmentHandler{
		service: svc,
	}
}

func (h *AppointmentHandler) Create(c *fiber.Ctx) error {
	var appointment models.Appointment
	if err := c.BodyParser(&appointment); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.Create(&appointment); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(appointment)
}

func (h *AppointmentHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	appointment, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if appointment == nil {
		return c.Status(404).JSON(fiber.Map{"error": "appointment not found"})
	}

	return c.JSON(appointment)
}

func (h *AppointmentHandler) GetByDate(c *fiber.Ctx) error {
	dateStr := c.Query("date")
	if dateStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "date is required"})
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid date format, use YYYY-MM-DD"})
	}

	appointments, err := h.service.GetByDate(date)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(appointments)
}

func (h *AppointmentHandler) GetByStylist(c *fiber.Ctx) error {
	stylistID, err := uuid.Parse(c.Params("stylistId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid stylist id"})
	}

	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")

	var startDate, endDate time.Time
	if startDateStr != "" {
		startDate, _ = time.Parse("2006-01-02", startDateStr)
	}
	if endDateStr != "" {
		endDate, _ = time.Parse("2006-01-02", endDateStr)
	}

	appointments, err := h.service.GetByStylist(stylistID, startDate, endDate)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(appointments)
}

func (h *AppointmentHandler) GetByCustomer(c *fiber.Ctx) error {
	customerID, err := uuid.Parse(c.Params("customerId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid customer id"})
	}

	appointments, err := h.service.GetByCustomer(customerID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(appointments)
}

func (h *AppointmentHandler) UpdateStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	var req struct {
		Status        string     `json:"status"`
		UseMembership bool       `json:"useMembership"`
		CardID        *uuid.UUID `json:"cardId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	status := models.AppointmentStatus(req.Status)
	if err := h.service.UpdateStatus(id, status, req.UseMembership, req.CardID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "status updated successfully"})
}

func (h *AppointmentHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	existing, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if existing == nil {
		return c.Status(404).JSON(fiber.Map{"error": "appointment not found"})
	}

	var appointment models.Appointment
	if err := c.BodyParser(&appointment); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	appointment.ID = id

	if err := h.service.Update(&appointment); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(appointment)
}

func (h *AppointmentHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	if err := h.service.Delete(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(204).Send(nil)
}

func (h *AppointmentHandler) GetAvailableStylists(c *fiber.Ctx) error {
	serviceID, err := uuid.Parse(c.Query("serviceId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid service id"})
	}

	dateStr := c.Query("date")
	if dateStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "date is required"})
	}

	startTime := c.Query("startTime")
	if startTime == "" {
		return c.Status(400).JSON(fiber.Map{"error": "startTime is required"})
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid date format, use YYYY-MM-DD"})
	}

	stylists, err := h.service.GetAvailableStylists(serviceID, date, startTime)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(stylists)
}

func (h *AppointmentHandler) GetAllAvailableSlots(c *fiber.Ctx) error {
	serviceID, err := uuid.Parse(c.Query("serviceId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid service id"})
	}

	dateStr := c.Query("date")
	if dateStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "date is required"})
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid date format, use YYYY-MM-DD"})
	}

	slots, err := h.service.GetAllAvailableSlots(date, serviceID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(slots)
}
