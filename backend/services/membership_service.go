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

type MembershipService struct{}

func NewMembershipService() *MembershipService {
	return &MembershipService{}
}

func (s *MembershipService) GenerateCardNumber() string {
	timestamp := time.Now().UnixMicro()
	return fmt.Sprintf("MC%d", timestamp)
}

func (s *MembershipService) Create(card *models.MembershipCard) error {
	if card.CardNumber == "" {
		card.CardNumber = s.GenerateCardNumber()
	}
	card.Status = models.MembershipStatusActive
	return config.DB.Create(card).Error
}

func (s *MembershipService) GetByID(id uuid.UUID) (*models.MembershipCard, error) {
	var card models.MembershipCard
	err := config.DB.Preload("Customer").Preload("Transactions").
		First(&card, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &card, nil
}

func (s *MembershipService) GetByCardNumber(cardNumber string) (*models.MembershipCard, error) {
	var card models.MembershipCard
	err := config.DB.Preload("Customer").Preload("Transactions").
		First(&card, "card_number = ?", cardNumber).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &card, nil
}

func (s *MembershipService) GetByCustomer(customerID uuid.UUID) ([]models.MembershipCard, error) {
	var cards []models.MembershipCard
	err := config.DB.Where("customer_id = ?", customerID).
		Order("created_at DESC").Find(&cards).Error
	return cards, err
}

func (s *MembershipService) GetAll() ([]models.MembershipCard, error) {
	var cards []models.MembershipCard
	err := config.DB.Preload("Customer").Order("created_at DESC").Find(&cards).Error
	return cards, err
}

func (s *MembershipService) Recharge(cardID uuid.UUID, amount float64, description string) error {
	if amount <= 0 {
		return errors.New("recharge amount must be greater than 0")
	}

	return config.DB.Transaction(func(tx *gorm.DB) error {
		var card models.MembershipCard
		if err := tx.First(&card, "id = ?", cardID).Error; err != nil {
			return err
		}

		if card.Status != models.MembershipStatusActive {
			return errors.New("membership card is not active")
		}

		balanceBefore := card.Balance
		card.Balance += amount
		card.TotalRecharge += amount

		if err := tx.Save(&card).Error; err != nil {
			return err
		}

		transaction := models.MembershipTransaction{
			CardID:          cardID,
			TransactionType: models.TransactionTypeRecharge,
			Amount:          amount,
			BalanceBefore:   balanceBefore,
			BalanceAfter:    card.Balance,
			Description:     description,
			CreatedAt:       time.Now(),
		}

		return tx.Create(&transaction).Error
	})
}

func (s *MembershipService) Consume(cardID uuid.UUID, amount float64, description string, appointmentID *uuid.UUID) error {
	if amount <= 0 {
		return errors.New("consume amount must be greater than 0")
	}

	return config.DB.Transaction(func(tx *gorm.DB) error {
		var card models.MembershipCard
		if err := tx.First(&card, "id = ?", cardID).Error; err != nil {
			return err
		}

		if card.Status != models.MembershipStatusActive {
			return errors.New("membership card is not active")
		}

		if card.Balance < amount {
			return errors.New("insufficient balance")
		}

		balanceBefore := card.Balance
		card.Balance -= amount
		card.TotalConsume += amount

		if err := tx.Save(&card).Error; err != nil {
			return err
		}

		transaction := models.MembershipTransaction{
			CardID:          cardID,
			TransactionType: models.TransactionTypeConsume,
			Amount:          amount,
			BalanceBefore:   balanceBefore,
			BalanceAfter:    card.Balance,
			Description:     description,
			AppointmentID:   appointmentID,
			CreatedAt:       time.Now(),
		}

		return tx.Create(&transaction).Error
	})
}

func (s *MembershipService) Refund(cardID uuid.UUID, amount float64, description string) error {
	if amount <= 0 {
		return errors.New("refund amount must be greater than 0")
	}

	return config.DB.Transaction(func(tx *gorm.DB) error {
		var card models.MembershipCard
		if err := tx.First(&card, "id = ?", cardID).Error; err != nil {
			return err
		}

		if card.Status != models.MembershipStatusActive {
			return errors.New("membership card is not active")
		}

		balanceBefore := card.Balance
		card.Balance += amount

		if err := tx.Save(&card).Error; err != nil {
			return err
		}

		transaction := models.MembershipTransaction{
			CardID:          cardID,
			TransactionType: models.TransactionTypeRefund,
			Amount:          amount,
			BalanceBefore:   balanceBefore,
			BalanceAfter:    card.Balance,
			Description:     description,
			CreatedAt:       time.Now(),
		}

		return tx.Create(&transaction).Error
	})
}

func (s *MembershipService) UpdateStatus(cardID uuid.UUID, status models.MembershipStatus) error {
	var card models.MembershipCard
	if err := config.DB.First(&card, "id = ?", cardID).Error; err != nil {
		return err
	}
	card.Status = status
	return config.DB.Save(&card).Error
}

func (s *MembershipService) GetTransactions(cardID uuid.UUID, limit int) ([]models.MembershipTransaction, error) {
	var transactions []models.MembershipTransaction
	query := config.DB.Where("card_id = ?", cardID).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	err := query.Find(&transactions).Error
	return transactions, err
}
