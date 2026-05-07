package services

import (
	"hair-salon-management/config"
	"hair-salon-management/models"
	"time"

	"github.com/google/uuid"
)

type StatisticsService struct{}

func NewStatisticsService() *StatisticsService {
	return &StatisticsService{}
}

type StylistStatistics struct {
	StylistID         uuid.UUID `json:"stylistId"`
	StylistName       string    `json:"stylistName"`
	TotalAppointments int64     `json:"totalAppointments"`
	CompletedAppointments int64 `json:"completedAppointments"`
	TotalRevenue      float64   `json:"totalRevenue"`
	AverageRevenue    float64   `json:"averageRevenue"`
	ProductSales      float64   `json:"productSales"`
	TotalRevenueWithProducts float64 `json:"totalRevenueWithProducts"`
}

type ServiceStatistics struct {
	ServiceID     uuid.UUID `json:"serviceId"`
	ServiceName   string    `json:"serviceName"`
	Category      string    `json:"category"`
	TotalBookings int64     `json:"totalBookings"`
	TotalRevenue  float64   `json:"totalRevenue"`
	AveragePrice  float64   `json:"averagePrice"`
}

type DailyStatistics struct {
	Date             time.Time `json:"date"`
	TotalAppointments int64   `json:"totalAppointments"`
	CompletedAppointments int64 `json:"completedAppointments"`
	TotalRevenue     float64   `json:"totalRevenue"`
	ProductSales     float64   `json:"productSales"`
	NewCustomers     int64     `json:"newCustomers"`
	MembershipRecharge float64 `json:"membershipRecharge"`
}

func (s *StatisticsService) GetStylistStatistics(stylistID uuid.UUID, startDate, endDate time.Time) (*StylistStatistics, error) {
	var stats StylistStatistics
	stats.StylistID = stylistID

	var stylist models.Stylist
	if err := config.DB.First(&stylist, "id = ?", stylistID).Error; err != nil {
		return nil, err
	}
	stats.StylistName = stylist.Name

	query := config.DB.Model(&models.Appointment{}).Where("stylist_id = ?", stylistID)
	if !startDate.IsZero() {
		query = query.Where("appointment_date >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("appointment_date <= ?", endDate)
	}

	query.Count(&stats.TotalAppointments)

	completedQuery := query.Where("status = ?", models.AppointmentStatusCompleted)
	completedQuery.Count(&stats.CompletedAppointments)

	var revenues []float64
	completedQuery.Pluck("total_price", &revenues)
	for _, r := range revenues {
		stats.TotalRevenue += r
	}
	if stats.CompletedAppointments > 0 {
		stats.AverageRevenue = stats.TotalRevenue / float64(stats.CompletedAppointments)
	}

	var productOrders []models.SalesOrder
	productQuery := config.DB.Model(&models.SalesOrder{}).Where("stylist_id = ?", stylistID)
	if !startDate.IsZero() {
		productQuery = productQuery.Where("created_at >= ?", startDate)
	}
	if !endDate.IsZero() {
		productQuery = productQuery.Where("created_at <= ?", endDate)
	}
	productQuery.Find(&productOrders)
	
	for _, order := range productOrders {
		stats.ProductSales += order.FinalAmount
	}

	stats.TotalRevenueWithProducts = stats.TotalRevenue + stats.ProductSales

	return &stats, nil
}

func (s *StatisticsService) GetAllStylistStatistics(startDate, endDate time.Time) ([]StylistStatistics, error) {
	var stylists []models.Stylist
	if err := config.DB.Where("is_active = ?", true).Find(&stylists).Error; err != nil {
		return nil, err
	}

	var statsList []StylistStatistics
	for _, stylist := range stylists {
		stats, err := s.GetStylistStatistics(stylist.ID, startDate, endDate)
		if err != nil {
			continue
		}
		statsList = append(statsList, *stats)
	}

	return statsList, nil
}

func (s *StatisticsService) GetServiceStatistics(startDate, endDate time.Time) ([]ServiceStatistics, error) {
	var services []models.Service
	if err := config.DB.Where("is_active = ?", true).Find(&services).Error; err != nil {
		return nil, err
	}

	var statsList []ServiceStatistics
	for _, service := range services {
		var stats ServiceStatistics
		stats.ServiceID = service.ID
		stats.ServiceName = service.Name
		stats.Category = string(service.Category)

		query := config.DB.Model(&models.Appointment{}).
			Where("service_id = ? AND status = ?", service.ID, models.AppointmentStatusCompleted)
		if !startDate.IsZero() {
			query = query.Where("appointment_date >= ?", startDate)
		}
		if !endDate.IsZero() {
			query = query.Where("appointment_date <= ?", endDate)
		}

		query.Count(&stats.TotalBookings)

		var revenues []float64
		query.Pluck("total_price", &revenues)
		for _, r := range revenues {
			stats.TotalRevenue += r
		}
		if stats.TotalBookings > 0 {
			stats.AveragePrice = stats.TotalRevenue / float64(stats.TotalBookings)
		}

		statsList = append(statsList, stats)
	}

	return statsList, nil
}

func (s *StatisticsService) GetDailyStatistics(startDate, endDate time.Time) ([]DailyStatistics, error) {
	if startDate.IsZero() {
		startDate = time.Now().AddDate(0, 0, -30)
	}
	if endDate.IsZero() {
		endDate = time.Now()
	}

	var statsList []DailyStatistics

	current := startDate
	for current.Before(endDate) || current.Equal(endDate) {
		var stats DailyStatistics
		stats.Date = current

		appointmentQuery := config.DB.Model(&models.Appointment{}).
			Where("DATE(appointment_date) = DATE(?)", current)

		appointmentQuery.Count(&stats.TotalAppointments)

		appointmentQuery.Where("status = ?", models.AppointmentStatusCompleted).
			Count(&stats.CompletedAppointments)

		var revenues []float64
		config.DB.Model(&models.Appointment{}).
			Where("DATE(appointment_date) = DATE(?) AND status = ?", current, models.AppointmentStatusCompleted).
			Pluck("total_price", &revenues)
		for _, r := range revenues {
			stats.TotalRevenue += r
		}

		var productOrders []models.SalesOrder
		config.DB.Where("DATE(created_at) = DATE(?)", current).Find(&productOrders)
		for _, order := range productOrders {
			stats.ProductSales += order.FinalAmount
		}

		config.DB.Model(&models.Customer{}).
			Where("DATE(created_at) = DATE(?)", current).
			Count(&stats.NewCustomers)

		var transactions []models.MembershipTransaction
		config.DB.Where("DATE(created_at) = DATE(?) AND transaction_type = ?", 
			current, models.TransactionTypeRecharge).Find(&transactions)
		for _, t := range transactions {
			stats.MembershipRecharge += t.Amount
		}

		statsList = append(statsList, stats)
		current = current.AddDate(0, 0, 1)
	}

	return statsList, nil
}

func (s *StatisticsService) GetOverviewStatistics(startDate, endDate time.Time) (map[string]interface{}, error) {
	if startDate.IsZero() {
		startDate = time.Now().AddDate(0, 0, -30)
	}
	if endDate.IsZero() {
		endDate = time.Now()
	}

	overview := make(map[string]interface{})

	var totalAppointments int64
	config.DB.Model(&models.Appointment{}).
		Where("appointment_date >= ? AND appointment_date <= ?", startDate, endDate).
		Count(&totalAppointments)
	overview["totalAppointments"] = totalAppointments

	var completedAppointments int64
	config.DB.Model(&models.Appointment{}).
		Where("appointment_date >= ? AND appointment_date <= ? AND status = ?", 
			startDate, endDate, models.AppointmentStatusCompleted).
		Count(&completedAppointments)
	overview["completedAppointments"] = completedAppointments

	var serviceRevenue float64
	config.DB.Model(&models.Appointment{}).
		Where("appointment_date >= ? AND appointment_date <= ? AND status = ?", 
			startDate, endDate, models.AppointmentStatusCompleted).
		Select("COALESCE(SUM(total_price), 0)").Scan(&serviceRevenue)
	overview["serviceRevenue"] = serviceRevenue

	var productSales float64
	config.DB.Model(&models.SalesOrder{}).
		Where("created_at >= ? AND created_at <= ?", startDate, endDate).
		Select("COALESCE(SUM(final_amount), 0)").Scan(&productSales)
	overview["productSales"] = productSales

	var membershipRecharge float64
	config.DB.Model(&models.MembershipTransaction{}).
		Where("created_at >= ? AND created_at <= ? AND transaction_type = ?", 
			startDate, endDate, models.TransactionTypeRecharge).
		Select("COALESCE(SUM(amount), 0)").Scan(&membershipRecharge)
	overview["membershipRecharge"] = membershipRecharge

	var newCustomers int64
	config.DB.Model(&models.Customer{}).
		Where("created_at >= ? AND created_at <= ?", startDate, endDate).
		Count(&newCustomers)
	overview["newCustomers"] = newCustomers

	var activeStylists int64
	config.DB.Model(&models.Stylist{}).Where("is_active = ?", true).Count(&activeStylists)
	overview["activeStylists"] = activeStylists

	var activeMembers int64
	config.DB.Model(&models.MembershipCard{}).Where("status = ?", models.MembershipStatusActive).Count(&activeMembers)
	overview["activeMembers"] = activeMembers

	overview["totalRevenue"] = serviceRevenue + productSales

	return overview, nil
}
