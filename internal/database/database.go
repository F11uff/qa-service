package database

import (
    "fmt"
    "log"
    "qa-service/internal/config"
    "qa-service/internal/domain"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func NewDB(cfg *config.Config) (*gorm.DB, error) {
    dsn := fmt.Sprintf(
        "host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
        cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
    )

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        return nil, err
    }

    err = db.AutoMigrate(&domain.Question{}, &domain.Answer{})
    if err != nil {
        return nil, err
    }

    log.Println("Database connection established and migrations applied")
    return db, nil
}