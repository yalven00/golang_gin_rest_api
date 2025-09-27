package database

import (
    "gin-api/models"
    "log"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
    database, err := gorm.Open(sqlite.Open("db_test.db"), &gorm.Config{})

    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }

    err = database.AutoMigrate(&models.User{})
    if err != nil {
        log.Fatal("Failed to migrate database:", err)
    }

    DB = database
}