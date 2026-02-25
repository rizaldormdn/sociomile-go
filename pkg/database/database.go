package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase() *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	var logLevel logger.LogLevel
	if os.Getenv("GIN_MODE") == "debug" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Warn
	}

	var db *gorm.DB
	var err error

	maxRetries := 10
	retryInterval := 3 * time.Second

	log.Printf("Connecting to database at %s:%s...",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"))

	for i := 0; i < maxRetries; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger:                 logger.Default.LogMode(logLevel),
			SkipDefaultTransaction: true,
			PrepareStmt:            true,
		})

		if err == nil {
			sqlDB, pingErr := db.DB()
			if pingErr == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				pingErr = sqlDB.PingContext(ctx)
				cancel()

				if pingErr == nil {
					log.Println("Database connected successfully!")
					break
				}
				err = pingErr
			}
		}

		if i < maxRetries-1 {
			log.Printf("Database connection attempt %d/%d failed: %v. Retrying in %v...",
				i+1, maxRetries, err, retryInterval)
			time.Sleep(retryInterval)
		} else {
			log.Printf("Database connection attempt %d/%d failed: %v",
				i+1, maxRetries, err)
		}
	}

	if err != nil {
		log.Fatalf("Failed to connect to database after %d attempts: %v", maxRetries, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB: %v", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatalf("Database ping failed after connection: %v", err)
	}

	DB = db
	return db
}
