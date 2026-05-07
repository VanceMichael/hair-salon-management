package main

import (
	"hair-salon-management/config"
	"hair-salon-management/handlers"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	config.InitDB()

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Authorization",
		ExposeHeaders:    "Content-Length",
	}))

	api := app.Group("/api")

	stylistHandler := handlers.NewStylistHandler()
	appointmentHandler := handlers.NewAppointmentHandler()
	serviceHandler := handlers.NewServiceHandler()
	membershipHandler := handlers.NewMembershipHandler()
	productHandler := handlers.NewProductHandler()
	salesHandler := handlers.NewSalesHandler()
	statisticsHandler := handlers.NewStatisticsHandler()
	customerHandler := handlers.NewCustomerHandler()
	skillHandler := handlers.NewSkillHandler()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Hair Salon Management System API is running",
		})
	})

	stylists := api.Group("/stylists")
	{
		stylists.Post("", stylistHandler.Create)
		stylists.Get("", stylistHandler.GetAll)
		stylists.Get("/:id", stylistHandler.GetByID)
		stylists.Put("/:id", stylistHandler.Update)
		stylists.Delete("/:id", stylistHandler.Delete)
		stylists.Post("/:id/skills", stylistHandler.AddSkill)
		stylists.Delete("/:id/skills/:skillId", stylistHandler.RemoveSkill)
		stylists.Put("/:id/schedule", stylistHandler.SetSchedule)
		stylists.Get("/:id/available-slots", stylistHandler.GetAvailableTimeSlots)
		stylists.Post("/:id/portfolio", stylistHandler.AddPortfolioItem)
		stylists.Get("/:id/portfolio", stylistHandler.GetPortfolioItems)
		stylists.Delete("/:id/portfolio/:itemId", stylistHandler.DeletePortfolioItem)
	}

	appointments := api.Group("/appointments")
	{
		appointments.Post("", appointmentHandler.Create)
		appointments.Get("", appointmentHandler.GetByDate)
		appointments.Get("/available-stylists", appointmentHandler.GetAvailableStylists)
		appointments.Get("/available-slots", appointmentHandler.GetAllAvailableSlots)
		appointments.Get("/:id", appointmentHandler.GetByID)
		appointments.Get("/stylist/:stylistId", appointmentHandler.GetByStylist)
		appointments.Get("/customer/:customerId", appointmentHandler.GetByCustomer)
		appointments.Put("/:id", appointmentHandler.Update)
		appointments.Put("/:id/status", appointmentHandler.UpdateStatus)
		appointments.Delete("/:id", appointmentHandler.Delete)
	}

	services := api.Group("/services")
	{
		services.Post("", serviceHandler.Create)
		services.Get("", serviceHandler.GetAll)
		services.Get("/category/:category", serviceHandler.GetByCategory)
		services.Get("/:id", serviceHandler.GetByID)
		services.Put("/:id", serviceHandler.Update)
		services.Delete("/:id", serviceHandler.Delete)
	}

	memberships := api.Group("/memberships")
	{
		memberships.Post("", membershipHandler.Create)
		memberships.Get("", membershipHandler.GetAll)
		memberships.Get("/card/:cardNumber", membershipHandler.GetByCardNumber)
		memberships.Get("/customer/:customerId", membershipHandler.GetByCustomer)
		memberships.Get("/:id", membershipHandler.GetByID)
		memberships.Post("/:id/recharge", membershipHandler.Recharge)
		memberships.Post("/:id/consume", membershipHandler.Consume)
		memberships.Post("/:id/refund", membershipHandler.Refund)
		memberships.Put("/:id/status", membershipHandler.UpdateStatus)
		memberships.Get("/:id/transactions", membershipHandler.GetTransactions)
	}

	products := api.Group("/products")
	{
		products.Post("", productHandler.Create)
		products.Get("", productHandler.GetAll)
		products.Get("/low-stock", productHandler.GetLowStock)
		products.Get("/category/:category", productHandler.GetByCategory)
		products.Get("/sku/:sku", productHandler.GetBySKU)
		products.Get("/:id", productHandler.GetByID)
		products.Put("/:id", productHandler.Update)
		products.Put("/:id/stock", productHandler.UpdateStock)
		products.Delete("/:id", productHandler.Delete)
	}

	sales := api.Group("/sales")
	{
		sales.Post("", salesHandler.CreateOrder)
		sales.Get("", salesHandler.GetAllOrders)
		sales.Get("/stylist/:stylistId", salesHandler.GetOrdersByStylist)
		sales.Get("/:id", salesHandler.GetOrderByID)
	}

	statistics := api.Group("/statistics")
	{
		statistics.Get("/overview", statisticsHandler.GetOverview)
		statistics.Get("/stylists", statisticsHandler.GetAllStylistStatistics)
		statistics.Get("/stylists/:stylistId", statisticsHandler.GetStylistStatistics)
		statistics.Get("/services", statisticsHandler.GetServiceStatistics)
		statistics.Get("/daily", statisticsHandler.GetDailyStatistics)
	}

	customers := api.Group("/customers")
	{
		customers.Post("", customerHandler.Create)
		customers.Get("", customerHandler.GetAll)
		customers.Get("/search", customerHandler.Search)
		customers.Get("/phone/:phone", customerHandler.GetByPhone)
		customers.Get("/:id", customerHandler.GetByID)
		customers.Put("/:id", customerHandler.Update)
		customers.Delete("/:id", customerHandler.Delete)
	}

	skills := api.Group("/skills")
	{
		skills.Post("", skillHandler.Create)
		skills.Get("", skillHandler.GetAll)
		skills.Get("/category/:category", skillHandler.GetByCategory)
		skills.Get("/:id", skillHandler.GetByID)
		skills.Put("/:id", skillHandler.Update)
		skills.Delete("/:id", skillHandler.Delete)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
