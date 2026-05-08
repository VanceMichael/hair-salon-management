package handlers

import (
	"hair-salon-management/models"
	"hair-salon-management/services"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type StylistHandler struct {
	service StylistService
}

func NewStylistHandler() *StylistHandler {
	return &StylistHandler{
		service: services.NewStylistService(),
	}
}

func NewStylistHandlerWithService(svc StylistService) *StylistHandler {
	return &StylistHandler{
		service: svc,
	}
}

func (h *StylistHandler) Create(c *fiber.Ctx) error {
	var stylist models.Stylist
	if err := c.BodyParser(&stylist); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.Create(&stylist); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(stylist)
}

func (h *StylistHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	stylist, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if stylist == nil {
		return c.Status(404).JSON(fiber.Map{"error": "stylist not found"})
	}

	return c.JSON(stylist)
}

func (h *StylistHandler) GetAll(c *fiber.Ctx) error {
	activeOnly := c.QueryBool("active", true)

	stylists, err := h.service.GetAll(activeOnly)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(stylists)
}

func (h *StylistHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	existing, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if existing == nil {
		return c.Status(404).JSON(fiber.Map{"error": "stylist not found"})
	}

	var updates map[string]interface{}
	if err := c.BodyParser(&updates); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.UpdatePartial(id, updates); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	updated, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(updated)
}

func (h *StylistHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	if err := h.service.Delete(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(204).Send(nil)
}

func (h *StylistHandler) AddSkill(c *fiber.Ctx) error {
	stylistID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid stylist id"})
	}

	var req struct {
		SkillID uuid.UUID `json:"skillId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.AddSkill(stylistID, req.SkillID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "skill added successfully"})
}

func (h *StylistHandler) RemoveSkill(c *fiber.Ctx) error {
	stylistID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid stylist id"})
	}

	skillID, err := uuid.Parse(c.Params("skillId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid skill id"})
	}

	if err := h.service.RemoveSkill(stylistID, skillID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "skill removed successfully"})
}

func (h *StylistHandler) SetSchedule(c *fiber.Ctx) error {
	stylistID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid stylist id"})
	}

	var schedules []models.Schedule
	if err := c.BodyParser(&schedules); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.SetSchedule(stylistID, schedules); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "schedule updated successfully"})
}

func (h *StylistHandler) GetAvailableTimeSlots(c *fiber.Ctx) error {
	stylistID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid stylist id"})
	}

	dateStr := c.Query("date")
	if dateStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "date is required"})
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid date format, use YYYY-MM-DD"})
	}

	duration := c.QueryInt("duration", 60)

	slots, err := h.service.GetAvailableTimeSlots(stylistID, date, duration)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"stylistId": stylistID,
		"date":      dateStr,
		"slots":     slots,
	})
}

func (h *StylistHandler) AddPortfolioItem(c *fiber.Ctx) error {
	stylistID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid stylist id"})
	}

	var item models.PortfolioItem
	if err := c.BodyParser(&item); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.AddPortfolioItem(stylistID, &item); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(item)
}

func (h *StylistHandler) GetPortfolioItems(c *fiber.Ctx) error {
	stylistID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid stylist id"})
	}

	items, err := h.service.GetPortfolioItems(stylistID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(items)
}

func (h *StylistHandler) DeletePortfolioItem(c *fiber.Ctx) error {
	stylistID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid stylist id"})
	}

	itemID, err := uuid.Parse(c.Params("itemId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid item id"})
	}

	if err := h.service.DeletePortfolioItem(stylistID, itemID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(204).Send(nil)
}
