package models

import (
    "gorm.io/gorm"
    "time"
)

type User struct {
    ID        uint           `json:"id" gorm:"primaryKey"`
    Name      string         `json:"name" binding:"required"`
    Email     string         `json:"email" binding:"required,email" gorm:"unique"`
    Age       int            `json:"age" binding:"gte=0,lte=130"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

type CreateUserInput struct {
    Name  string `json:"name" binding:"required"`
    Email string `json:"email" binding:"required,email"`
    Age   int    `json:"age" binding:"gte=0,lte=130"`
}

type UpdateUserInput struct {
    Name  string `json:"name"`
    Email string `json:"email" binding:"omitempty,email"`
    Age   int    `json:"age" binding:"omitempty,gte=0,lte=130"`
}