package services

import (
	"errors"
	"fmt"
	"hair-salon-management/config"
	"hair-salon-management/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductService struct{}

func NewProductService() *ProductService {
	return &ProductService{}
}

func (s *ProductService) Create(product *models.Product) error {
	return config.DB.Create(product).Error
}

func (s *ProductService) GetByID(id uuid.UUID) (*models.Product, error) {
	var product models.Product
	err := config.DB.First(&product, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

func (s *ProductService) GetBySKU(sku string) (*models.Product, error) {
	var product models.Product
	err := config.DB.First(&product, "sku = ?", sku).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

func (s *ProductService) GetAll(activeOnly bool) ([]models.Product, error) {
	var products []models.Product
	query := config.DB.Model(&models.Product{})
	
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	
	err := query.Order("category ASC, name ASC").Find(&products).Error
	return products, err
}

func (s *ProductService) GetByCategory(category string) ([]models.Product, error) {
	var products []models.Product
	err := config.DB.Where("category = ? AND is_active = ?", category, true).
		Order("name ASC").Find(&products).Error
	return products, err
}

func (s *ProductService) GetLowStock() ([]models.Product, error) {
	var products []models.Product
	err := config.DB.Where("stock <= min_stock AND is_active = ?", true).
		Order("stock ASC").Find(&products).Error
	return products, err
}

func (s *ProductService) Update(product *models.Product) error {
	return config.DB.Save(product).Error
}

func (s *ProductService) UpdateStock(id uuid.UUID, quantity int) error {
	return config.DB.Model(&models.Product{}).Where("id = ?", id).
		Update("stock", gorm.Expr("stock + ?", quantity)).Error
}

func (s *ProductService) Delete(id uuid.UUID) error {
	return config.DB.Delete(&models.Product{}, "id = ?", id).Error
}

type SalesService struct {
	productService *ProductService
}

func NewSalesService() *SalesService {
	return &SalesService{
		productService: NewProductService(),
	}
}

func (s *SalesService) GenerateOrderNumber() string {
	timestamp := time.Now().UnixMicro()
	return fmt.Sprintf("SO%d", timestamp)
}

func (s *SalesService) CreateOrder(order *models.SalesOrder) error {
	if order.OrderNumber == "" {
		order.OrderNumber = s.GenerateOrderNumber()
	}

	return config.DB.Transaction(func(tx *gorm.DB) error {
		var totalAmount float64
		for i := range order.Items {
			product, err := s.productService.GetByID(order.Items[i].ProductID)
			if err != nil {
				return err
			}
			if product == nil {
				return errors.New("product not found")
			}
			if product.Stock < order.Items[i].Quantity {
				return fmt.Errorf("insufficient stock for product: %s", product.Name)
			}

			order.Items[i].UnitPrice = product.SellPrice
			order.Items[i].Subtotal = product.SellPrice * float64(order.Items[i].Quantity)
			totalAmount += order.Items[i].Subtotal
		}

		order.TotalAmount = totalAmount
		if order.FinalAmount == 0 {
			order.FinalAmount = totalAmount - order.Discount
		}

		if err := tx.Create(order).Error; err != nil {
			return err
		}

		for _, item := range order.Items {
			if err := tx.Model(&models.Product{}).Where("id = ?", item.ProductID).
				Update("stock", gorm.Expr("stock - ?", item.Quantity)).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *SalesService) GetOrderByID(id uuid.UUID) (*models.SalesOrder, error) {
	var order models.SalesOrder
	err := config.DB.Preload("Items").Preload("Items.Product").
		First(&order, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (s *SalesService) GetAllOrders(startDate, endDate time.Time) ([]models.SalesOrder, error) {
	var orders []models.SalesOrder
	query := config.DB.Preload("Items").Preload("Items.Product")

	if !startDate.IsZero() {
		query = query.Where("created_at >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("created_at <= ?", endDate)
	}

	err := query.Order("created_at DESC").Find(&orders).Error
	return orders, err
}

func (s *SalesService) GetOrdersByStylist(stylistID uuid.UUID, startDate, endDate time.Time) ([]models.SalesOrder, error) {
	var orders []models.SalesOrder
	query := config.DB.Preload("Items").Preload("Items.Product").
		Where("stylist_id = ?", stylistID)

	if !startDate.IsZero() {
		query = query.Where("created_at >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("created_at <= ?", endDate)
	}

	err := query.Order("created_at DESC").Find(&orders).Error
	return orders, err
}
