package services

import (
	"errors"
	"hair-salon-management/config"
	"hair-salon-management/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomerService struct{}

func NewCustomerService() *CustomerService {
	return &CustomerService{}
}

func (s *CustomerService) Create(customer *models.Customer) error {
	var existing models.Customer
	err := config.DB.Where("phone = ?", customer.Phone).First(&existing).Error
	if err == nil {
		return errors.New("customer with this phone already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return config.DB.Create(customer).Error
}

func (s *CustomerService) GetByID(id uuid.UUID) (*models.Customer, error) {
	var customer models.Customer
	err := config.DB.Preload("MembershipCards").
		First(&customer, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &customer, nil
}

func (s *CustomerService) GetByPhone(phone string) (*models.Customer, error) {
	var customer models.Customer
	err := config.DB.Preload("MembershipCards").
		First(&customer, "phone = ?", phone).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &customer, nil
}

func (s *CustomerService) GetAll() ([]models.Customer, error) {
	var customers []models.Customer
	err := config.DB.Preload("MembershipCards").
		Order("created_at DESC").Find(&customers).Error
	return customers, err
}

func (s *CustomerService) Search(keyword string) ([]models.Customer, error) {
	var customers []models.Customer
	err := config.DB.Preload("MembershipCards").
		Where("name ILIKE ? OR phone ILIKE ? OR email ILIKE ?", 
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%").
		Order("name ASC").Find(&customers).Error
	return customers, err
}

func (s *CustomerService) Update(customer *models.Customer) error {
	return config.DB.Save(customer).Error
}

func (s *CustomerService) Delete(id uuid.UUID) error {
	return config.DB.Delete(&models.Customer{}, "id = ?", id).Error
}

type SkillService struct{}

func NewSkillService() *SkillService {
	return &SkillService{}
}

func (s *SkillService) Create(skill *models.Skill) error {
	var existing models.Skill
	err := config.DB.Where("name = ?", skill.Name).First(&existing).Error
	if err == nil {
		return errors.New("skill with this name already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return config.DB.Create(skill).Error
}

func (s *SkillService) GetByID(id uuid.UUID) (*models.Skill, error) {
	var skill models.Skill
	err := config.DB.First(&skill, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &skill, nil
}

func (s *SkillService) GetAll() ([]models.Skill, error) {
	var skills []models.Skill
	err := config.DB.Order("name ASC").Find(&skills).Error
	return skills, err
}

func (s *SkillService) GetByCategory(category models.ServiceCategory) ([]models.Skill, error) {
	var skills []models.Skill
	err := config.DB.Where("category = ?", category).
		Order("name ASC").Find(&skills).Error
	return skills, err
}

func (s *SkillService) Update(skill *models.Skill) error {
	return config.DB.Save(skill).Error
}

func (s *SkillService) Delete(id uuid.UUID) error {
	return config.DB.Delete(&models.Skill{}, "id = ?", id).Error
}
