package handlers

import (
	"hair-salon-management/models"
	"hair-salon-management/services"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type MembershipHandler struct {
	service *services.MembershipService
}

func NewMembershipHandler() *MembershipHandler {
	return &MembershipHandler{
		service: services.NewMembershipService(),
	}
}

func (h *MembershipHandler) Create(c *fiber.Ctx) error {
	var card models.MembershipCard
	if err := c.BodyParser(&card); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.Create(&card); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(card)
}

func (h *MembershipHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	card, err := h.service.GetByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if card == nil {
		return c.Status(404).JSON(fiber.Map{"error": "membership card not found"})
	}

	return c.JSON(card)
}

func (h *MembershipHandler) GetByCardNumber(c *fiber.Ctx) error {
	cardNumber := c.Params("cardNumber")

	card, err := h.service.GetByCardNumber(cardNumber)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if card == nil {
		return c.Status(404).JSON(fiber.Map{"error": "membership card not found"})
	}

	return c.JSON(card)
}

func (h *MembershipHandler) GetByCustomer(c *fiber.Ctx) error {
	customerID, err := uuid.Parse(c.Params("customerId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid customer id"})
	}

	cards, err := h.service.GetByCustomer(customerID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(cards)
}

func (h *MembershipHandler) GetAll(c *fiber.Ctx) error {
	cards, err := h.service.GetAll()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(cards)
}

func (h *MembershipHandler) Recharge(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	var req struct {
		Amount      float64 `json:"amount"`
		Description string  `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.Recharge(id, req.Amount, req.Description); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "recharge successful"})
}

func (h *MembershipHandler) Consume(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	var req struct {
		Amount        float64    `json:"amount"`
		Description   string     `json:"description"`
		AppointmentID *uuid.UUID `json:"appointmentId"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.Consume(id, req.Amount, req.Description, req.AppointmentID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "consume successful"})
}

func (h *MembershipHandler) Refund(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	var req struct {
		Amount      float64 `json:"amount"`
		Description string  `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.Refund(id, req.Amount, req.Description); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "refund successful"})
}

func (h *MembershipHandler) UpdateStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	status := models.MembershipStatus(req.Status)
	if err := h.service.UpdateStatus(id, status); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "status updated successfully"})
}

func (h *MembershipHandler) GetTransactions(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	limit := c.QueryInt("limit", 0)

	transactions, err := h.service.GetTransactions(id, limit)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(transactions)
}
