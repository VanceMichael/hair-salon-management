package config

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitTestDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	err = DB.Exec(`
	CREATE TABLE IF NOT EXISTS skills (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		description TEXT,
		category TEXT,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS stylists (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		phone TEXT UNIQUE,
		email TEXT,
		skill_level TEXT NOT NULL DEFAULT 'junior',
		description TEXT,
		avatar_url TEXT,
		is_active BOOLEAN DEFAULT true,
		max_daily_hours INTEGER DEFAULT 8,
		max_weekly_hours INTEGER DEFAULT 40,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS portfolio_items (
		id TEXT PRIMARY KEY,
		stylist_id TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		image_url TEXT NOT NULL,
		tags TEXT,
		sort_order INTEGER DEFAULT 0,
		is_featured BOOLEAN DEFAULT false,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS schedules (
		id TEXT PRIMARY KEY,
		stylist_id TEXT NOT NULL,
		day_of_week TEXT NOT NULL,
		start_time TEXT NOT NULL,
		end_time TEXT NOT NULL,
		is_working_day INTEGER DEFAULT 1
	);

	CREATE TABLE IF NOT EXISTS services (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		description TEXT,
		price REAL NOT NULL,
		duration INTEGER NOT NULL,
		is_active BOOLEAN DEFAULT true,
		sort_order INTEGER DEFAULT 0,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS customers (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		phone TEXT UNIQUE NOT NULL,
		email TEXT,
		gender TEXT,
		birthday DATETIME,
		notes TEXT,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS appointments (
		id TEXT PRIMARY KEY,
		customer_id TEXT NOT NULL,
		stylist_id TEXT NOT NULL,
		service_id TEXT NOT NULL,
		appointment_date DATETIME NOT NULL,
		start_time TEXT NOT NULL,
		end_time TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		notes TEXT,
		total_price REAL,
		used_membership BOOLEAN DEFAULT false,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS membership_cards (
		id TEXT PRIMARY KEY,
		customer_id TEXT NOT NULL,
		card_number TEXT UNIQUE NOT NULL,
		card_type TEXT NOT NULL,
		balance REAL NOT NULL DEFAULT 0,
		total_recharge REAL NOT NULL DEFAULT 0,
		total_consume REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'active',
		discount_rate REAL DEFAULT 1.0,
		expiry_date DATETIME,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS membership_transactions (
		id TEXT PRIMARY KEY,
		card_id TEXT NOT NULL,
		transaction_type TEXT NOT NULL,
		amount REAL NOT NULL,
		balance_before REAL NOT NULL,
		balance_after REAL NOT NULL,
		description TEXT,
		appointment_id TEXT,
		created_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS products (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		category TEXT,
		brand TEXT,
		description TEXT,
		sku TEXT UNIQUE,
		barcode TEXT,
		cost_price REAL NOT NULL,
		sell_price REAL NOT NULL,
		stock INTEGER NOT NULL DEFAULT 0,
		min_stock INTEGER DEFAULT 10,
		max_stock INTEGER DEFAULT 100,
		image_url TEXT,
		is_active BOOLEAN DEFAULT true,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS sales_orders (
		id TEXT PRIMARY KEY,
		order_number TEXT UNIQUE NOT NULL,
		customer_id TEXT,
		stylist_id TEXT,
		total_amount REAL NOT NULL,
		discount REAL DEFAULT 0,
		final_amount REAL NOT NULL,
		payment_method TEXT,
		notes TEXT,
		created_at DATETIME,
		updated_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS sales_order_items (
		id TEXT PRIMARY KEY,
		order_id TEXT NOT NULL,
		product_id TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		unit_price REAL NOT NULL,
		subtotal REAL NOT NULL
	);

	CREATE TABLE IF NOT EXISTS stylist_skills (
		stylist_id TEXT NOT NULL,
		skill_id TEXT NOT NULL,
		PRIMARY KEY (stylist_id, skill_id)
	);
	`).Error

	if err != nil {
		panic("failed to create tables: " + err.Error())
	}
}

func CleanTestDB() {
	tables := []string{
		"membership_transactions",
		"membership_cards",
		"sales_order_items",
		"sales_orders",
		"appointments",
		"portfolio_items",
		"schedules",
		"stylist_skills",
		"skills",
		"stylists",
		"services",
		"customers",
		"products",
	}

	for _, table := range tables {
		DB.Exec("DELETE FROM " + table)
	}
}
