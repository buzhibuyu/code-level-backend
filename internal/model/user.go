package model

import "gorm.io/gorm"

type User struct {
	Nickname string `gorm:"size:50;not null"`
	Account  string `gorm:"size:50;uniqueIndex;not null"`
	Email    string `gorm:"size:100;uniqueIndex;not null"`
	Password string `gorm:"size:255;not null"`
	Avatar   string `gorm:"size:255"`
	Status   int8   `gorm:"not null;default:1"`
	gorm.Model
}
