package services

import (
	"errors"
	"hair-salon-management/config"
	"hair-salon-management/models"
	"unicode"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ServiceService struct{}

func NewServiceService() *ServiceService {
	return &ServiceService{}
}

func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 && (unicode.IsLower(rune(s[i-1])) || (i+1 < len(s) && unicode.IsLower(rune(s[i+1])))) {
				result = append(result, '_')
			}
			result = append(result, unicode.ToLower(r))
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}

func convertMapKeysToSnakeCase(m map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m {
		result[toSnakeCase(k)] = v
	}
	return result
}

func (s *ServiceService) Create(service *models.Service) error {
	return config.DB.Create(service).Error
}

func (s *ServiceService) GetByID(id uuid.UUID) (*models.Service, error) {
	var service models.Service
	err := config.DB.First(&service, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &service, nil
}

func (s *ServiceService) GetAll(activeOnly bool) ([]models.Service, error) {
	var services []models.Service
	query := config.DB.Model(&models.Service{})
	
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	
	err := query.Order("category ASC, sort_order ASC, name ASC").Find(&services).Error
	return services, err
}

func (s *ServiceService) GetByCategory(category models.ServiceCategory) ([]models.Service, error) {
	var services []models.Service
	err := config.DB.Where("category = ? AND is_active = ?", category, true).
		Order("sort_order ASC, name ASC").Find(&services).Error
	return services, err
}

func (s *ServiceService) Update(service *models.Service) error {
	return config.DB.Save(service).Error
}

func (s *ServiceService) UpdatePartial(id uuid.UUID, updates map[string]interface{}) error {
	snakeCaseUpdates := convertMapKeysToSnakeCase(updates)
	return config.DB.Model(&models.Service{}).Where("id = ?", id).Updates(snakeCaseUpdates).Error
}

func (s *ServiceService) Delete(id uuid.UUID) error {
	return config.DB.Delete(&models.Service{}, "id = ?", id).Error
}
