package main

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// connectDB opens the Postgres connection pool ONCE at startup.
// Your original code called gorm.Open() inside the request handler,
// which opens a brand-new connection pool on every single HTTP request —
// expensive and will exhaust DB connections under any real load.
func connectDB() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("missing DATABASE_URL env var")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// AutoMigrate keeps the schema in sync with the models above.
	// Fine for an assignment of this size; a real production system
	// would use versioned migrations instead.
	if err := db.AutoMigrate(&User{}, &Ticket{}); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}
