package database

import (
	"log"

	"backend-go/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	var count int64
	if err := db.Model(&model.User{}).Count(&count).Error; err != nil {
		log.Printf("failed to count users: %v", err)
		return
	}
	if count > 0 {
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("failed to hash seed password: %v", err)
		return
	}

	user := model.User{
		Name:     "Demo User",
		Email:    "demo@moonlay.test",
		Password: string(passwordHash),
	}

	if err := db.Create(&user).Error; err != nil {
		log.Printf("failed to create seed user: %v", err)
	}
}

